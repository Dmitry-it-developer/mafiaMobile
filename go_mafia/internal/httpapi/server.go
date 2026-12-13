// Package httpapi exposes the REST API and the WebSocket endpoint.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gomafia/server/internal/auth"
	"github.com/gomafia/server/internal/game"
	"github.com/gomafia/server/internal/hub"
	"github.com/gomafia/server/internal/store"
)

type Server struct {
	store  store.Store
	hub    *hub.Hub
	tokens *auth.Tokens
	log    *slog.Logger
	login  *rateLimiter // login/register/upgrade
	guests *rateLimiter // anonymous sessions: a whole company behind one Wi-Fi registers at once

	tokenTTL    time.Duration
	trustProxy  bool
	corsOrigins map[string]struct{}
}

type Options struct {
	TokenTTL   time.Duration // lifetime of regular account tokens
	TrustProxy bool          // trust X-Forwarded-For (behind Caddy/nginx)
	// Per-IP limits per minute; 0 means the default (20 logins, 60 guests).
	LoginPerMinute, GuestPerMinute int
	// AllowedOrigins is the exact browser Origin allowlist. Empty uses
	// DefaultCORSOrigins (localhost / 127.0.0.1 on port 8081). "*" is ignored.
	AllowedOrigins []string
}

func New(st store.Store, h *hub.Hub, tokens *auth.Tokens, log *slog.Logger, opt Options) *Server {
	if opt.TokenTTL == 0 {
		opt.TokenTTL = 30 * 24 * time.Hour
	}
	if opt.LoginPerMinute == 0 {
		opt.LoginPerMinute = 20
	}
	if opt.GuestPerMinute == 0 {
		opt.GuestPerMinute = 60
	}
	return &Server{store: st, hub: h, tokens: tokens, log: log,
		login:    newRateLimiter(opt.LoginPerMinute, time.Minute),
		guests:   newRateLimiter(opt.GuestPerMinute, time.Minute),
		tokenTTL: opt.TokenTTL, trustProxy: opt.TrustProxy,
		corsOrigins: resolveCORSOrigins(opt.AllowedOrigins)}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)

	mux.HandleFunc("POST /api/v1/auth/register", s.register)
	mux.HandleFunc("POST /api/v1/auth/login", s.loginHandler)
	mux.HandleFunc("POST /api/v1/auth/guest", s.guest)
	mux.HandleFunc("POST /api/v1/auth/upgrade", s.authed(s.upgrade))
	mux.HandleFunc("POST /api/v1/auth/refresh", s.authed(s.refresh))

	mux.HandleFunc("GET /api/v1/me", s.authed(s.me))
	mux.HandleFunc("GET /api/v1/me/active-room", s.authed(s.activeRoom))
	mux.HandleFunc("GET /api/v1/me/stats", s.authed(s.stats))

	mux.HandleFunc("POST /api/v1/rooms", s.authed(s.createRoom))
	mux.HandleFunc("GET /api/v1/rooms/{code}", s.authed(s.getRoom))
	mux.HandleFunc("PATCH /api/v1/rooms/{code}", s.authed(s.updateRoom))
	mux.HandleFunc("POST /api/v1/rooms/{code}/join", s.authed(s.joinRoom))
	mux.HandleFunc("PATCH /api/v1/rooms/{code}/me", s.authed(s.renameInRoom))
	mux.HandleFunc("POST /api/v1/rooms/{code}/leave", s.authed(s.leaveRoom))
	mux.HandleFunc("DELETE /api/v1/rooms/{code}/members/{userID}", s.authed(s.kickMember))
	mux.HandleFunc("POST /api/v1/rooms/{code}/start", s.authed(s.startGame))
	mux.HandleFunc("POST /api/v1/rooms/{code}/rematch", s.authed(s.rematch))

	mux.HandleFunc("GET /api/v1/balance", s.authed(s.balance))

	mux.HandleFunc("GET /api/v1/history", s.authed(s.history))
	mux.HandleFunc("GET /api/v1/history/{gameID}", s.authed(s.historyEntry))

	mux.HandleFunc("GET /api/v1/ws", s.websocket)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, &game.Error{Code: game.CodeNotFound, Message: "Метод не найден"})
	})
	// CORS sits on the mux so OPTIONS is answered before auth, rate limits,
	// and the 404 catch-all. Native clients send no Origin and are unchanged.
	return s.recoverer(s.logRequests(s.cors(mux)))
}

// ---------------------------------------------------------------- helpers

type ctxKey struct{}

func userID(r *http.Request) int64 { return r.Context().Value(ctxKey{}).(int64) }

func bearer(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if len(h) > 7 && strings.EqualFold(h[:7], "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

func (s *Server) authed(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		uid, err := s.tokens.Parse(bearer(r))
		if err != nil {
			writeError(w, &game.Error{Code: game.CodeUnauthorized, Message: "Требуется вход в аккаунт"})
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, uid)))
	}
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(v); err != nil {
		writeError(w, &game.Error{Code: game.CodeBadRequest, Message: "Некорректный JSON в теле запроса"})
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func statusFor(code string) int {
	switch code {
	case game.CodeUnauthorized, game.CodeInvalidCredential:
		return http.StatusUnauthorized
	case game.CodeNotOwner, game.CodeNotMember:
		return http.StatusForbidden
	case game.CodeRoomNotFound, game.CodeNotFound:
		return http.StatusNotFound
	case game.CodeNameTaken, game.CodeRoomFull, game.CodeGameStarted, game.CodeAlreadyInRoom,
		game.CodeUsernameTaken, game.CodeWrongPhase, game.CodeGamePaused, game.CodeGameNotActive,
		game.CodeAlreadyPaused, game.CodeNotPaused, game.CodeOwnerCannotLeave:
		return http.StatusConflict
	case game.CodeInternal:
		return http.StatusInternalServerError
	case game.CodeBadRequest, game.CodeUnknownCommand:
		return http.StatusBadRequest
	case "rate_limited":
		return http.StatusTooManyRequests
	}
	return http.StatusUnprocessableEntity
}

func writeError(w http.ResponseWriter, err error) {
	var ge *game.Error
	if !errors.As(err, &ge) {
		ge = &game.Error{Code: game.CodeInternal, Message: "Внутренняя ошибка сервера, попробуйте ещё раз"}
	}
	writeJSON(w, statusFor(ge.Code), map[string]any{"error": ge})
}

func (s *Server) internal(w http.ResponseWriter, err error) {
	s.log.Error("internal error", "err", err)
	writeError(w, err)
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) { w.status = code; w.ResponseWriter.WriteHeader(code) }

// Hijack/Flush passthrough is needed by the WebSocket upgrader.
func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/ws" {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)
		s.log.Info("http", "method", r.Method, "path", r.URL.Path, "status", sw.status, "dur_ms", time.Since(start).Milliseconds())
	})
}

func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				s.log.Error("panic", "value", v, "path", r.URL.Path)
				writeError(w, nil)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "db_unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func pathInt(r *http.Request, name string) (int64, bool) {
	v, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	return v, err == nil && v > 0
}
