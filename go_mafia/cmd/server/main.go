package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gomafia/server/internal/auth"
	"github.com/gomafia/server/internal/httpapi"
	"github.com/gomafia/server/internal/hub"
	"github.com/gomafia/server/internal/store"
)

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func envDuration(log *slog.Logger, key string, def time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		log.Warn("bad duration, using default", "key", key, "value", v)
		return def
	}
	return d
}

func envInt(log *slog.Logger, key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		log.Warn("bad integer, using default", "key", key, "value", v)
		return def
	}
	return n
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	addr := env("HTTP_ADDR", ":8080")
	dsn := env("DATABASE_URL", "")
	secret := env("JWT_SECRET", "")

	var st store.Store
	if dsn == "" {
		log.Warn("DATABASE_URL is empty: using in-memory storage, data will be lost on restart")
		st = store.NewMemory()
		if secret == "" {
			// A random per-process secret: tokens cannot be forged, and they
			// die with the process together with the in-memory data anyway.
			var b [32]byte
			if _, err := rand.Read(b[:]); err != nil {
				return err
			}
			secret = hex.EncodeToString(b[:])
			log.Warn("JWT_SECRET is empty: using a random secret, tokens are invalid after restart")
		}
	} else {
		if len(secret) < 32 {
			return errors.New("JWT_SECRET must be set and at least 32 characters long")
		}
		connectCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		pg, err := connectWithRetry(connectCtx, log, dsn)
		cancel()
		if err != nil {
			return err
		}
		st = pg
	}
	defer st.Close()

	cfg := hub.DefaultConfig()
	cfg.DisconnectGrace = envDuration(log, "DISCONNECT_GRACE", cfg.DisconnectGrace)
	cfg.InviteURL = env("INVITE_URL", cfg.InviteURL)
	h := hub.New(st, cfg, log)
	if err := h.Restore(ctx); err != nil {
		return err
	}
	go h.Run(ctx)

	tokenTTL := envDuration(log, "TOKEN_TTL", 30*24*time.Hour)
	tokens := auth.NewTokens(secret, tokenTTL)
	srv := &http.Server{
		Addr: addr,
		Handler: httpapi.New(st, h, tokens, log, httpapi.Options{
			TokenTTL:       tokenTTL,
			TrustProxy:     env("TRUST_PROXY", "false") == "true",
			LoginPerMinute: envInt(log, "LOGIN_RATE_PER_MIN", 20),
			GuestPerMinute: envInt(log, "GUEST_RATE_PER_MIN", 60),
			AllowedOrigins: httpapi.ParseCORSOrigins(env("CORS_ALLOWED_ORIGINS", "")),
		}).Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", addr)
		errCh <- srv.ListenAndServe()
	}()
	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
	}
	log.Info("shutting down")
	h.Shutdown()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func connectWithRetry(ctx context.Context, log *slog.Logger, dsn string) (*store.Postgres, error) {
	for {
		pg, err := store.NewPostgres(ctx, dsn)
		if err == nil {
			return pg, nil
		}
		log.Warn("database not ready, retrying", "err", err)
		select {
		case <-ctx.Done():
			return nil, err
		case <-time.After(2 * time.Second):
		}
	}
}
