package httpapi

import (
	"net/http"
	"strings"
)

const (
	corsAllowMethods = "GET, POST, PATCH, DELETE, OPTIONS"
	corsAllowHeaders = "Authorization, Content-Type, Idempotency-Key"
	corsMaxAge       = "600"
)

// DefaultCORSOrigins are the browser origins allowed when CORS_ALLOWED_ORIGINS is empty.
// These match Expo web on the same Windows machine as the API (http://localhost:8081).
var DefaultCORSOrigins = []string{
	"http://localhost:8081",
	"http://127.0.0.1:8081",
}

// ParseCORSOrigins splits a comma-separated env list into exact origins.
// "*" and empty entries are dropped: a wildcard would let any website call the API.
func ParseCORSOrigins(raw string) []string {
	seen := make(map[string]struct{})
	var out []string
	for _, part := range strings.Split(raw, ",") {
		origin := normalizeOrigin(part)
		if origin == "" || origin == "*" {
			continue
		}
		if _, ok := seen[origin]; ok {
			continue
		}
		seen[origin] = struct{}{}
		out = append(out, origin)
	}
	return out
}

func normalizeOrigin(s string) string {
	return strings.TrimRight(strings.TrimSpace(s), "/")
}

func resolveCORSOrigins(configured []string) map[string]struct{} {
	list := configured
	if len(list) == 0 {
		list = DefaultCORSOrigins
	}
	allowed := make(map[string]struct{}, len(list))
	for _, o := range list {
		o = normalizeOrigin(o)
		if o == "" || o == "*" {
			continue
		}
		allowed[o] = struct{}{}
	}
	if len(allowed) == 0 {
		for _, o := range DefaultCORSOrigins {
			allowed[o] = struct{}{}
		}
	}
	return allowed
}

// cors answers browser preflight before auth, rate limits, and the 404 catch-all.
// Requests without Origin (native apps, curl, bots) pass through unchanged.
func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			// Responses differ by Origin (allowed vs denied), so caches must not reuse them.
			w.Header().Add("Vary", "Origin")
			if _, ok := s.corsOrigins[origin]; ok {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Methods", corsAllowMethods)
				w.Header().Set("Access-Control-Allow-Headers", corsAllowHeaders)
			}
		}
		if r.Method == http.MethodOptions {
			if origin != "" {
				if _, ok := s.corsOrigins[origin]; ok {
					w.Header().Set("Access-Control-Max-Age", corsMaxAge)
					w.Header().Add("Vary", "Access-Control-Request-Method")
					w.Header().Add("Vary", "Access-Control-Request-Headers")
				}
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
