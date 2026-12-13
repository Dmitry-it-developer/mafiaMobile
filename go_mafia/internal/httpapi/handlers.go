package httpapi

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gomafia/server/internal/auth"
	"github.com/gomafia/server/internal/game"
	"github.com/gomafia/server/internal/hub"
	"github.com/gomafia/server/internal/store"
)

// ---------------------------------------------------------------- auth

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type authResponse struct {
	Token     string     `json:"token"`
	ExpiresAt time.Time  `json:"expires_at"`
	User      store.User `json:"user"`
}

func (s *Server) issue(w http.ResponseWriter, status int, u store.User) {
	ttl := s.tokenTTL
	if u.IsGuest {
		ttl = auth.GuestTTL
	}
	tok, exp, err := s.tokens.IssueTTL(u.ID, time.Now(), ttl)
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, status, authResponse{Token: tok, ExpiresAt: exp, User: u})
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	if !s.login.allow(clientIP(r, s.trustProxy)) {
		writeError(w, &game.Error{Code: "rate_limited", Message: "Слишком много попыток, подождите минуту"})
		return
	}
	var c credentials
	if !readJSON(w, r, &c) {
		return
	}
	c.Username = strings.TrimSpace(c.Username)
	if msg := auth.ValidateUsername(c.Username); msg != "" {
		writeError(w, &game.Error{Code: game.CodeValidation, Message: msg, Field: "username"})
		return
	}
	if msg := auth.ValidatePassword(c.Password); msg != "" {
		writeError(w, &game.Error{Code: game.CodeValidation, Message: msg, Field: "password"})
		return
	}
	hash, err := auth.HashPassword(c.Password)
	if err != nil {
		s.internal(w, err)
		return
	}
	u, err := s.store.CreateUser(r.Context(), c.Username, hash)
	if errors.Is(err, store.ErrUsernameTaken) {
		writeError(w, &game.Error{Code: game.CodeUsernameTaken, Message: "Этот логин уже занят", Field: "username"})
		return
	}
	if err != nil {
		s.internal(w, err)
		return
	}
	s.issue(w, http.StatusCreated, u)
}

// guest creates an anonymous account (no personal data). The client stores
// the token; it is the only way back into this account.
func (s *Server) guest(w http.ResponseWriter, r *http.Request) {
	if !s.guests.allow(clientIP(r, s.trustProxy)) {
		writeError(w, &game.Error{Code: "rate_limited", Message: "Слишком много попыток, подождите минуту"})
		return
	}
	u, err := s.store.CreateGuest(r.Context())
	if err != nil {
		s.internal(w, err)
		return
	}
	s.issue(w, http.StatusCreated, u)
}

// upgrade attaches a username and password to the current guest account,
// so history survives reinstalling the app or changing the phone.
func (s *Server) upgrade(w http.ResponseWriter, r *http.Request) {
	if !s.login.allow(clientIP(r, s.trustProxy)) {
		writeError(w, &game.Error{Code: "rate_limited", Message: "Слишком много попыток, подождите минуту"})
		return
	}
	var c credentials
	if !readJSON(w, r, &c) {
		return
	}
	c.Username = strings.TrimSpace(c.Username)
	if msg := auth.ValidateUsername(c.Username); msg != "" {
		writeError(w, &game.Error{Code: game.CodeValidation, Message: msg, Field: "username"})
		return
	}
	if msg := auth.ValidatePassword(c.Password); msg != "" {
		writeError(w, &game.Error{Code: game.CodeValidation, Message: msg, Field: "password"})
		return
	}
	hash, err := auth.HashPassword(c.Password)
	if err != nil {
		s.internal(w, err)
		return
	}
	u, err := s.store.SetCredentials(r.Context(), userID(r), c.Username, hash)
	switch {
	case errors.Is(err, store.ErrUsernameTaken):
		writeError(w, &game.Error{Code: game.CodeUsernameTaken, Message: "Этот логин уже занят", Field: "username"})
	case errors.Is(err, store.ErrNotGuest):
		writeError(w, &game.Error{Code: "not_guest", Message: "У аккаунта уже есть логин и пароль"})
	case errors.Is(err, store.ErrNotFound):
		writeError(w, &game.Error{Code: game.CodeUnauthorized, Message: "Аккаунт не найден"})
	case err != nil:
		s.internal(w, err)
	default:
		s.issue(w, http.StatusOK, u)
	}
}

func (s *Server) loginHandler(w http.ResponseWriter, r *http.Request) {
	if !s.login.allow(clientIP(r, s.trustProxy)) {
		writeError(w, &game.Error{Code: "rate_limited", Message: "Слишком много попыток, подождите минуту"})
		return
	}
	var c credentials
	if !readJSON(w, r, &c) {
		return
	}
	bad := &game.Error{Code: game.CodeInvalidCredential, Message: "Неверный логин или пароль"}
	u, err := s.store.UserByUsername(r.Context(), strings.TrimSpace(c.Username))
	if err == nil && u.IsGuest {
		err = store.ErrNotFound
	}
	if errors.Is(err, store.ErrNotFound) {
		auth.CheckDummy(c.Password)
		writeError(w, bad)
		return
	}
	if err != nil {
		s.internal(w, err)
		return
	}
	if !auth.CheckPassword(u.PasswordHash, c.Password) {
		writeError(w, bad)
		return
	}
	s.issue(w, http.StatusOK, u)
}

// refresh issues a fresh token for the current account (call it on app
// start so a guest session never expires while the app is in use).
func (s *Server) refresh(w http.ResponseWriter, r *http.Request) {
	u, err := s.store.UserByID(r.Context(), userID(r))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, &game.Error{Code: game.CodeUnauthorized, Message: "Аккаунт не найден"})
		return
	}
	if err != nil {
		s.internal(w, err)
		return
	}
	s.issue(w, http.StatusOK, u)
}

// stats returns the player's aggregated statistics and a fun title.
func (s *Server) stats(w http.ResponseWriter, r *http.Request) {
	recs, _, err := s.store.History(r.Context(), userID(r), 100000, 0)
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, game.ComputeStats(userID(r), recs))
}

// balance recommends a fair role composition for the given number of players,
// learned from the results of finished games on this server.
func (s *Server) balance(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.Atoi(r.URL.Query().Get("players"))
	if err != nil || n < game.MinPlayers || n > game.MaxPlayers {
		writeError(w, &game.Error{Code: game.CodeValidation, Field: "players",
			Message: fmt.Sprintf("Количество игроков: от %d до %d", game.MinPlayers, game.MaxPlayers)})
		return
	}
	stats, err := s.store.CompositionStats(r.Context(), n)
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, game.Recommend(n, stats))
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	u, err := s.store.UserByID(r.Context(), userID(r))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, &game.Error{Code: game.CodeUnauthorized, Message: "Аккаунт не найден"})
		return
	}
	if err != nil {
		s.internal(w, err)
		return
	}
	resp := map[string]any{"user": u, "active_room_code": nil}
	if rm := s.hub.ActiveRoom(u.ID); rm != nil {
		resp["active_room_code"] = rm.Code()
	}
	writeJSON(w, http.StatusOK, resp)
}

// activeRoom returns the lobby/game the user is in, to restore the session.
func (s *Server) activeRoom(w http.ResponseWriter, r *http.Request) {
	rm := s.hub.ActiveRoom(userID(r))
	if rm == nil {
		writeJSON(w, http.StatusOK, map[string]any{"room": nil})
		return
	}
	v, err := rm.View(userID(r))
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"room": nil})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"room": v})
}

// ---------------------------------------------------------------- rooms

type createRoomRequest struct {
	Name       string             `json:"name"`
	Mode       game.OwnerMode     `json:"mode"`
	MaxPlayers int                `json:"max_players"`
	Settings   game.SettingsPatch `json:"settings"`
}

func (s *Server) createRoom(w http.ResponseWriter, r *http.Request) {
	var req createRoomRequest
	if !readJSON(w, r, &req) {
		return
	}
	settings := game.DefaultSettings(req.MaxPlayers)
	if req.MaxPlayers == 0 && req.Settings.MaxPlayers != nil {
		settings = game.DefaultSettings(*req.Settings.MaxPlayers)
	}
	settings.Apply(req.Settings)
	_, v, err := s.hub.CreateRoom(r.Context(), userID(r), req.Name, req.Mode, settings)
	if err != nil {
		writeRoomError(s, w, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func writeRoomError(s *Server, w http.ResponseWriter, err error) {
	var ge *game.Error
	if errors.As(err, &ge) {
		writeError(w, ge)
		return
	}
	s.internal(w, err)
}

func (s *Server) getRoom(w http.ResponseWriter, r *http.Request) {
	rm, err := s.hub.Get(r.PathValue("code"))
	if err != nil {
		writeError(w, err)
		return
	}
	v, err := rm.View(userID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// exec runs a room command over HTTP and returns the caller's fresh view.
func (s *Server) exec(w http.ResponseWriter, r *http.Request, cmd hub.Command, viewAfter bool) {
	rm, err := s.hub.Get(r.PathValue("code"))
	if err != nil {
		writeError(w, err)
		return
	}
	cmd.ID = r.Header.Get("Idempotency-Key")
	if err := rm.Exec(r.Context(), userID(r), cmd); err != nil {
		writeRoomError(s, w, err)
		return
	}
	if !viewAfter {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	v, err := rm.View(userID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) updateRoom(w http.ResponseWriter, r *http.Request) {
	var patch game.SettingsPatch
	if !readJSON(w, r, &patch) {
		return
	}
	payload, _ := jsonRaw(patch)
	s.exec(w, r, hub.Command{Type: "update_settings", Payload: payload}, true)
}

func (s *Server) joinRoom(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	_, v, err := s.hub.Join(r.Context(), userID(r), r.PathValue("code"), req.Name)
	if err != nil {
		writeRoomError(s, w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) renameInRoom(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if !readJSON(w, r, &req) {
		return
	}
	payload, _ := jsonRaw(req)
	s.exec(w, r, hub.Command{Type: "rename", Payload: payload}, true)
}

func (s *Server) leaveRoom(w http.ResponseWriter, r *http.Request) {
	s.exec(w, r, hub.Command{Type: "leave"}, false)
}

func (s *Server) kickMember(w http.ResponseWriter, r *http.Request) {
	target, ok := pathInt(r, "userID")
	if !ok {
		writeError(w, &game.Error{Code: game.CodeBadRequest, Message: "Некорректный идентификатор игрока"})
		return
	}
	payload, _ := jsonRaw(map[string]int64{"user_id": target})
	s.exec(w, r, hub.Command{Type: "kick", Payload: payload}, true)
}

func (s *Server) startGame(w http.ResponseWriter, r *http.Request) {
	s.exec(w, r, hub.Command{Type: "start_game"}, true)
}

func (s *Server) rematch(w http.ResponseWriter, r *http.Request) {
	s.exec(w, r, hub.Command{Type: "rematch"}, true)
}

// ---------------------------------------------------------------- history

func (s *Server) history(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	items, total, err := s.store.History(r.Context(), userID(r), limit, offset)
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items":  items,
		"total":  total,
		"limit":  limit,
		"offset": offset,
		"notice": "История видна только вам. Она привязана к этой сессии и не восстановится после удаления приложения или на другом устройстве — если не привязать логин и пароль",
	})
}

func (s *Server) historyEntry(w http.ResponseWriter, r *http.Request) {
	id, ok := pathInt(r, "gameID")
	if !ok {
		writeError(w, &game.Error{Code: game.CodeBadRequest, Message: "Некорректный идентификатор партии"})
		return
	}
	h, err := s.store.HistoryEntry(r.Context(), userID(r), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, &game.Error{Code: game.CodeNotFound, Message: "Партия не найдена в вашей истории"})
		return
	}
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, h)
}

// ---------------------------------------------------------------- rate limit

// rateLimiter is a tiny fixed-window limiter per client IP for auth endpoints.
type rateLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   map[string]*window
}

type window struct {
	start time.Time
	n     int
}

func newRateLimiter(limit int, per time.Duration) *rateLimiter {
	return &rateLimiter{limit: limit, window: per, hits: map[string]*window{}}
}

func (l *rateLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if len(l.hits) > 10000 {
		for k, w := range l.hits {
			if now.Sub(w.start) > l.window {
				delete(l.hits, k)
			}
		}
	}
	w := l.hits[key]
	if w == nil || now.Sub(w.start) > l.window {
		l.hits[key] = &window{start: now, n: 1}
		return true
	}
	w.n++
	return w.n <= l.limit
}

// clientIP returns the caller address. X-Forwarded-For is trusted only when
// the server runs behind a reverse proxy (TRUST_PROXY=true); otherwise anyone
// could bypass the rate limit by sending a fake header. The proxy appends the
// real peer address, so the last entry is the one it saw.
func clientIP(r *http.Request, trustProxy bool) string {
	if xff := r.Header.Get("X-Forwarded-For"); trustProxy && xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[len(parts)-1])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
