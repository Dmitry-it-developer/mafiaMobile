package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gomafia/server/internal/auth"
	"github.com/gomafia/server/internal/hub"
	"github.com/gomafia/server/internal/store"
)

func TestParseCORSOrigins(t *testing.T) {
	if got := ParseCORSOrigins(""); len(got) != 0 {
		t.Fatalf("empty: %v", got)
	}
	got := ParseCORSOrigins(" http://192.168.1.10:8081 ,http://localhost:8081/, * ,http://localhost:8081")
	want := []string{"http://192.168.1.10:8081", "http://localhost:8081"}
	if len(got) != len(want) {
		t.Fatalf("parsed %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("parsed %v, want %v", got, want)
		}
	}
	if got := ParseCORSOrigins("*"); len(got) != 0 {
		t.Fatalf("wildcard must be dropped: %v", got)
	}
}

func TestResolveCORSOriginsDefaultAndStar(t *testing.T) {
	def := resolveCORSOrigins(nil)
	if _, ok := def["http://localhost:8081"]; !ok {
		t.Fatal("default must allow localhost:8081")
	}
	if _, ok := def["http://127.0.0.1:8081"]; !ok {
		t.Fatal("default must allow 127.0.0.1:8081")
	}
	star := resolveCORSOrigins([]string{"*"})
	if _, ok := star["*"]; ok {
		t.Fatal("must never allow *")
	}
	if len(star) != len(def) {
		t.Fatalf("star fallback: %v", star)
	}
	lan := resolveCORSOrigins([]string{"http://192.168.1.10:8081"})
	if _, ok := lan["http://localhost:8081"]; ok {
		t.Fatal("explicit list replaces defaults")
	}
	if _, ok := lan["http://192.168.1.10:8081"]; !ok {
		t.Fatal("explicit LAN origin missing")
	}
}

func corsHandler(t *testing.T, opt Options) http.Handler {
	t.Helper()
	st := store.NewMemory()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := hub.New(st, hub.DefaultConfig(), log)
	t.Cleanup(h.Shutdown)
	return New(st, h, auth.NewTokens("test-secret-test-secret-test-secret", time.Hour), log, opt).Handler()
}

func doCORS(h http.Handler, method, path, origin string, hdr map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func headerCSVHas(h http.Header, key, want string) bool {
	var parts []string
	for _, v := range h.Values(key) {
		parts = append(parts, strings.Split(v, ",")...)
	}
	for _, p := range parts {
		if strings.EqualFold(strings.TrimSpace(p), want) {
			return true
		}
	}
	return false
}

func TestCORSAllowedOriginRequest(t *testing.T) {
	h := corsHandler(t, Options{})
	origin := "http://localhost:8081"
	rec := doCORS(h, http.MethodGet, "/healthz", origin, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != origin {
		t.Fatalf("ACAO %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
	if !headerCSVHas(rec.Header(), "Access-Control-Allow-Methods", "GET") ||
		!headerCSVHas(rec.Header(), "Access-Control-Allow-Methods", "POST") ||
		!headerCSVHas(rec.Header(), "Access-Control-Allow-Methods", "PATCH") ||
		!headerCSVHas(rec.Header(), "Access-Control-Allow-Methods", "DELETE") ||
		!headerCSVHas(rec.Header(), "Access-Control-Allow-Methods", "OPTIONS") {
		t.Fatalf("methods %q", rec.Header().Get("Access-Control-Allow-Methods"))
	}
	if !headerCSVHas(rec.Header(), "Access-Control-Allow-Headers", "Authorization") ||
		!headerCSVHas(rec.Header(), "Access-Control-Allow-Headers", "Content-Type") ||
		!headerCSVHas(rec.Header(), "Access-Control-Allow-Headers", "Idempotency-Key") {
		t.Fatalf("headers %q", rec.Header().Get("Access-Control-Allow-Headers"))
	}
	if !headerCSVHas(rec.Header(), "Vary", "Origin") {
		t.Fatalf("Vary %v", rec.Header().Values("Vary"))
	}
	denied := doCORS(h, http.MethodGet, "/api/v1/me", origin, nil)
	if denied.Code != http.StatusUnauthorized {
		t.Fatalf("unauth %d", denied.Code)
	}
	if denied.Header().Get("Access-Control-Allow-Origin") != origin {
		t.Fatal("error responses must still carry CORS for the browser")
	}
}

func TestCORSDisallowedOrigin(t *testing.T) {
	h := corsHandler(t, Options{})
	rec := doCORS(h, http.MethodGet, "/healthz", "http://evil.example", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	if acao := rec.Header().Get("Access-Control-Allow-Origin"); acao != "" {
		t.Fatalf("must not reflect disallowed origin, got %q", acao)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") == "*" {
		t.Fatal("must not use *")
	}
	if !headerCSVHas(rec.Header(), "Vary", "Origin") {
		t.Fatalf("disallowed origin still varies: %v", rec.Header().Values("Vary"))
	}
}

func TestCORSPreflightBeforeAuthRateLimitAndRoute(t *testing.T) {
	h := corsHandler(t, Options{GuestPerMinute: 1})
	origin := "http://127.0.0.1:8081"
	preflightHdr := map[string]string{
		"Access-Control-Request-Method":  "GET",
		"Access-Control-Request-Headers": "Authorization, Content-Type, Idempotency-Key",
	}

	me := doCORS(h, http.MethodOptions, "/api/v1/me", origin, preflightHdr)
	if me.Code != http.StatusNoContent {
		t.Fatalf("authed route preflight %d, want 204 (must not 401)", me.Code)
	}
	if me.Header().Get("Access-Control-Allow-Origin") != origin {
		t.Fatalf("preflight ACAO %q", me.Header().Get("Access-Control-Allow-Origin"))
	}
	if me.Header().Get("Access-Control-Max-Age") != corsMaxAge {
		t.Fatalf("max-age %q", me.Header().Get("Access-Control-Max-Age"))
	}

	missing := doCORS(h, http.MethodOptions, "/api/v1/no-such-route", origin, preflightHdr)
	if missing.Code != http.StatusNoContent {
		t.Fatalf("unknown route preflight %d, want 204 (must not 404)", missing.Code)
	}

	guestPre := doCORS(h, http.MethodOptions, "/api/v1/auth/guest", origin, map[string]string{
		"Access-Control-Request-Method": "POST",
	})
	if guestPre.Code != http.StatusNoContent {
		t.Fatalf("guest preflight %d", guestPre.Code)
	}
	guest := doCORS(h, http.MethodPost, "/api/v1/auth/guest", origin, nil)
	if guest.Code != http.StatusCreated {
		t.Fatalf("guest after preflight %d (preflight must not consume rate limit)", guest.Code)
	}
	if guest.Header().Get("Access-Control-Allow-Origin") != origin {
		t.Fatalf("guest ACAO %q", guest.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestCORSNativeNoOriginUnchanged(t *testing.T) {
	h := corsHandler(t, Options{})
	rec := doCORS(h, http.MethodGet, "/healthz", "", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	for _, key := range []string{
		"Access-Control-Allow-Origin",
		"Access-Control-Allow-Methods",
		"Access-Control-Allow-Headers",
		"Access-Control-Max-Age",
	} {
		if v := rec.Header().Get(key); v != "" {
			t.Fatalf("native request must not set %s, got %q", key, v)
		}
	}
	if _, ok := rec.Header()["Vary"]; ok {
		t.Fatalf("native request must not set Vary, got %v", rec.Header().Values("Vary"))
	}

	unauth := doCORS(h, http.MethodGet, "/api/v1/me", "", nil)
	if unauth.Code != http.StatusUnauthorized {
		t.Fatalf("native unauth %d, want 401", unauth.Code)
	}
}

func TestCORSConfiguredLANOrigin(t *testing.T) {
	lan := "http://192.168.1.10:8081"
	h := corsHandler(t, Options{AllowedOrigins: []string{lan}})
	ok := doCORS(h, http.MethodGet, "/healthz", lan, nil)
	if ok.Header().Get("Access-Control-Allow-Origin") != lan {
		t.Fatalf("LAN ACAO %q", ok.Header().Get("Access-Control-Allow-Origin"))
	}
	denied := doCORS(h, http.MethodGet, "/healthz", "http://localhost:8081", nil)
	if denied.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("defaults must not apply when an explicit list is set")
	}
}

func TestCORSDisallowedPreflightHasNoAllowOrigin(t *testing.T) {
	h := corsHandler(t, Options{})
	rec := doCORS(h, http.MethodOptions, "/api/v1/me", "https://attacker.test", map[string]string{
		"Access-Control-Request-Method": "GET",
	})
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status %d", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("disallowed preflight ACAO %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
}
