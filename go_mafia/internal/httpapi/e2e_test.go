package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/gomafia/server/internal/auth"
	"github.com/gomafia/server/internal/game"
	"github.com/gomafia/server/internal/hub"
	"github.com/gomafia/server/internal/store"
)

type env struct {
	suffix string
	t      *testing.T
	srv    *httptest.Server
	hub    *hub.Hub
}

// testStore uses PostgreSQL when TEST_DATABASE_URL is set, memory otherwise.
func testStore(t *testing.T) store.Store {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		return store.NewMemory()
	}
	pg, err := store.NewPostgres(context.Background(), dsn)
	if err != nil {
		t.Fatalf("postgres: %v", err)
	}
	t.Cleanup(pg.Close)
	return pg
}

func newEnv(t *testing.T, st store.Store) *env {
	t.Helper()
	if st == nil {
		st = testStore(t)
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	cfg := hub.DefaultConfig()
	cfg.DisconnectGrace = 50 * time.Millisecond
	h := hub.New(st, cfg, log)
	api := New(st, h, auth.NewTokens("test-secret-test-secret-test-secret", time.Hour), log, Options{})
	api.login = newRateLimiter(1000, time.Minute)
	api.guests = newRateLimiter(1000, time.Minute)
	srv := httptest.NewServer(api.Handler())
	t.Cleanup(func() { h.Shutdown(); srv.Close() })
	return &env{t: t, srv: srv, hub: h, suffix: fmt.Sprintf("%x", time.Now().UnixNano()&0xffffffff)}
}

type user struct {
	e     *env
	token string
	id    int64
	name  string
}

func (e *env) call(method, path, token string, body any, out any) int {
	e.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.srv.URL+path, rd)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			e.t.Fatalf("%s %s: decode %q: %v", method, path, data, err)
		}
	}
	return resp.StatusCode
}

type apiErr struct {
	Error game.Error `json:"error"`
}

func (e *env) register(name string) *user {
	e.t.Helper()
	name = name + "_" + e.suffix
	var resp struct {
		Token string     `json:"token"`
		User  store.User `json:"user"`
	}
	if code := e.call("POST", "/api/v1/auth/register", "", map[string]string{"username": name, "password": "secret123"}, &resp); code != 201 {
		e.t.Fatalf("register %s: %d", name, code)
	}
	return &user{e: e, token: resp.Token, id: resp.User.ID, name: name}
}

// ---------------------------------------------------------------- ws client

var cmdSeq atomic.Int64

type wsClient struct {
	t      *testing.T
	conn   *websocket.Conn
	mu     sync.Mutex
	states []game.View
	acks   map[string]hub.Envelope
	events []hub.Envelope
	notify chan struct{}
	closed bool
}

func (u *user) connect(code string) *wsClient {
	u.e.t.Helper()
	url := "ws" + strings.TrimPrefix(u.e.srv.URL, "http") + "/api/v1/ws?room=" + code
	h := http.Header{"Authorization": {"Bearer " + u.token}}
	conn, resp, err := websocket.DefaultDialer.Dial(url, h)
	if err != nil {
		status := 0
		if resp != nil {
			status = resp.StatusCode
		}
		u.e.t.Fatalf("dial %s: %v (%d)", u.name, err, status)
	}
	c := &wsClient{t: u.e.t, conn: conn, acks: map[string]hub.Envelope{}, notify: make(chan struct{}, 1)}
	go c.readLoop()
	return c
}

func (c *wsClient) readLoop() {
	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			c.mu.Lock()
			c.closed = true
			c.mu.Unlock()
			c.ping()
			return
		}
		var raw struct {
			hub.Envelope
			Payload json.RawMessage `json:"payload"`
		}
		_ = json.Unmarshal(data, &raw)
		c.mu.Lock()
		switch raw.Type {
		case "state":
			var v game.View
			_ = json.Unmarshal(raw.Payload, &v)
			c.states = append(c.states, v)
		case "ack":
			c.acks[raw.ID] = raw.Envelope
		default:
			env := raw.Envelope
			env.Payload = string(raw.Payload)
			c.events = append(c.events, env)
		}
		c.mu.Unlock()
		c.ping()
	}
}

func (c *wsClient) ping() {
	select {
	case c.notify <- struct{}{}:
	default:
	}
}

func (c *wsClient) waitFor(desc string, cond func() bool) {
	c.t.Helper()
	deadline := time.After(3 * time.Second)
	for {
		c.mu.Lock()
		ok := cond()
		c.mu.Unlock()
		if ok {
			return
		}
		select {
		case <-c.notify:
		case <-time.After(20 * time.Millisecond):
		case <-deadline:
			c.t.Fatalf("timeout waiting for %s", desc)
		}
	}
}

// send issues a command and waits for its ack. It returns the error, if any.
func (c *wsClient) send(typ string, payload any) *game.Error {
	c.t.Helper()
	// Command IDs must be unique per user across reconnects (clients use UUIDs).
	id := fmt.Sprintf("cmd-%d", cmdSeq.Add(1))
	return c.sendID(id, typ, payload)
}

func (c *wsClient) sendID(id, typ string, payload any) *game.Error {
	c.t.Helper()
	msg := map[string]any{"id": id, "type": typ}
	if payload != nil {
		msg["payload"] = payload
	}
	if err := c.conn.WriteJSON(msg); err != nil {
		c.t.Fatal(err)
	}
	var ack hub.Envelope
	c.waitFor("ack "+id, func() bool {
		a, ok := c.acks[id]
		ack = a
		return ok
	})
	if ack.OK != nil && *ack.OK {
		return nil
	}
	return ack.Error
}

func (c *wsClient) must(typ string, payload any) {
	c.t.Helper()
	if err := c.send(typ, payload); err != nil {
		c.t.Fatalf("%s failed: %v", typ, err)
	}
}

func (c *wsClient) last() game.View {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.states) == 0 {
		return game.View{}
	}
	return c.states[len(c.states)-1]
}

func (c *wsClient) waitState(desc string, cond func(v game.View) bool) game.View {
	c.t.Helper()
	var got game.View
	c.waitFor(desc, func() bool {
		if len(c.states) == 0 {
			return false
		}
		got = c.states[len(c.states)-1]
		return cond(got)
	})
	return got
}

func (c *wsClient) hasEvent(typ string) bool {
	for _, e := range c.events {
		if e.Type == typ {
			return true
		}
	}
	return false
}

func phaseIs(p game.Phase) func(game.View) bool {
	return func(v game.View) bool { return v.Game != nil && v.Game.Phase == p && !v.Game.Paused }
}

// ---------------------------------------------------------------- tests

func TestAuthFlow(t *testing.T) {
	e := newEnv(t, nil)
	var errResp apiErr
	if code := e.call("POST", "/api/v1/auth/register", "", map[string]string{"username": "a", "password": "secret123"}, &errResp); code != 422 {
		t.Fatalf("short username: %d", code)
	}
	u := e.register("alice")
	if code := e.call("POST", "/api/v1/auth/register", "", map[string]string{"username": strings.ToUpper(u.name), "password": "secret123"}, &errResp); code != 409 || errResp.Error.Code != game.CodeUsernameTaken {
		t.Fatalf("duplicate: %d %+v", code, errResp)
	}
	if code := e.call("POST", "/api/v1/auth/login", "", map[string]string{"username": u.name, "password": "wrong"}, &errResp); code != 401 {
		t.Fatalf("wrong password: %d", code)
	}
	var login struct{ Token string }
	if code := e.call("POST", "/api/v1/auth/login", "", map[string]string{"username": strings.ToUpper(u.name[:1]) + u.name[1:], "password": "secret123"}, &login); code != 200 || login.Token == "" {
		t.Fatalf("login: %d", code)
	}
	var me struct{ User store.User }
	if code := e.call("GET", "/api/v1/me", login.Token, nil, &me); code != 200 || me.User.ID != u.id {
		t.Fatalf("me: %d %+v", code, me)
	}
	if code := e.call("GET", "/api/v1/me", "garbage", nil, nil); code != 401 {
		t.Fatalf("bad token: %d", code)
	}
	if code := e.call("GET", "/api/v1/history", "", nil, nil); code != 401 {
		t.Fatalf("history without token: %d", code)
	}
}

func TestFullGame(t *testing.T) {
	e := newEnv(t, nil)
	owner := e.register("owner")
	users := []*user{owner}
	for i := 1; i <= 5; i++ {
		users = append(users, e.register(fmt.Sprintf("player%d", i)))
	}

	// Create a room for 6 with custom timers.
	var room game.View
	code := e.call("POST", "/api/v1/rooms", owner.token, map[string]any{
		"name": "Ведущий Олег", "mode": "player", "max_players": 6,
		"settings": map[string]any{"mafia_count": 1, "doctor_count": 1, "night_seconds": 15},
	}, &room)
	if code != 201 || len(room.Room.Code) != 6 || room.Room.Settings.NightSeconds != 15 || room.Room.Settings.DiscussionSeconds != 180 {
		t.Fatalf("create room: %d %+v", code, room.Room)
	}
	rc := room.Room.Code

	// Owner connects first and sees others joining.
	ows := owner.connect(rc)
	ows.waitState("owner connected", func(v game.View) bool { return len(v.Players) == 1 && v.Players[0].Connected })

	var errResp apiErr
	if c := e.call("POST", "/api/v1/rooms/ZZZZZZ/join", users[1].token, map[string]string{"name": "Аня"}, &errResp); c != 404 || errResp.Error.Code != game.CodeRoomNotFound {
		t.Fatalf("bad code: %d", c)
	}
	names := []string{"", "Аня", "Борис", "Вика", "Гоша", "Дима"}
	for i := 1; i <= 5; i++ {
		var v game.View
		if c := e.call("POST", "/api/v1/rooms/"+strings.ToLower(rc)+"/join", users[i].token, map[string]string{"name": names[i]}, &v); c != 200 {
			t.Fatalf("join %d: %d", i, c)
		}
	}
	ows.waitState("6 players", func(v game.View) bool { return len(v.Players) == 6 })

	// Name collision and a 7th player.
	extra := e.register("extra")
	if c := e.call("POST", "/api/v1/rooms/"+rc+"/join", extra.token, map[string]string{"name": "Seventh"}, &errResp); c != 409 || errResp.Error.Code != game.CodeRoomFull {
		t.Fatalf("7th player: %d %+v", c, errResp)
	}

	// Rename and duplicate name.
	if c := e.call("PATCH", "/api/v1/rooms/"+rc+"/me", users[1].token, map[string]string{"name": "борис"}, &errResp); c != 409 {
		t.Fatalf("duplicate rename: %d", c)
	}
	if c := e.call("PATCH", "/api/v1/rooms/"+rc+"/me", users[1].token, map[string]string{"name": "Анна"}, nil); c != 200 {
		t.Fatalf("rename: %d", c)
	}

	// Kick player 5 (connected) and let them rejoin.
	p5 := users[5].connect(rc)
	p5.waitState("p5 state", func(v game.View) bool { return v.Room.Code == rc })
	if c := e.call("DELETE", fmt.Sprintf("/api/v1/rooms/%s/members/%d", rc, users[5].id), users[1].token, nil, &errResp); c != 403 {
		t.Fatalf("non-owner kick: %d", c)
	}
	if c := e.call("DELETE", fmt.Sprintf("/api/v1/rooms/%s/members/%d", rc, users[5].id), owner.token, nil, nil); c != 200 {
		t.Fatalf("kick: %d", c)
	}
	p5.waitFor("kicked event", func() bool { return p5.hasEvent("kicked") && p5.closed })
	ows.waitState("5 players", func(v game.View) bool { return len(v.Players) == 5 })
	if c := e.call("POST", "/api/v1/rooms/"+rc+"/join", users[5].token, map[string]string{"name": "Дима"}, nil); c != 200 {
		t.Fatalf("rejoin: %d", c)
	}

	// Invalid composition blocks start.
	if err := ows.send("update_settings", map[string]any{"mafia_count": 3}); err == nil || err.Code != game.CodeInvalidRoles {
		t.Fatalf("expected invalid roles, got %v", err)
	}
	ows.must("update_settings", map[string]any{"mafia_count": 2, "doctor_count": 1})

	// Everyone connects.
	clients := map[int64]*wsClient{owner.id: ows}
	for i := 1; i <= 5; i++ {
		clients[users[i].id] = users[i].connect(rc)
	}
	for _, c := range clients {
		c.waitState("all connected", func(v game.View) bool {
			if len(v.Players) != 6 {
				return false
			}
			for _, p := range v.Players {
				if !p.Connected {
					return false
				}
			}
			return true
		})
	}
	if err := clients[users[1].id].send("start_game", nil); err == nil || err.Code != game.CodeNotOwner {
		t.Fatalf("non-owner start: %v", err)
	}
	ows.must("start_game", nil)

	// Roles: everyone sees only allowed roles.
	roles := map[int64]game.Role{}
	for uid, c := range clients {
		v := c.waitState("role reveal", phaseIs(game.PhaseRoleReveal))
		roles[uid] = v.Me.Role
		for _, p := range v.Players {
			if p.UserID == uid || p.Role == game.RoleNone {
				continue
			}
			if !(v.Me.Role == game.RoleMafia && p.Role == game.RoleMafia) {
				t.Fatalf("user %d (%s) sees role of %d", uid, v.Me.Role, p.UserID)
			}
		}
	}
	var mafia, doctors, civilians []int64
	for uid, r := range roles {
		switch r {
		case game.RoleMafia:
			mafia = append(mafia, uid)
		case game.RoleDoctor:
			doctors = append(doctors, uid)
		default:
			civilians = append(civilians, uid)
		}
	}
	if len(mafia) != 2 || len(doctors) != 1 || len(civilians) != 3 {
		t.Fatalf("roles: %v", roles)
	}

	for _, c := range clients {
		c.must("confirm_role", nil)
	}
	for _, c := range clients {
		c.waitState("night 1", phaseIs(game.PhaseNight))
	}

	// Night 1: mafia kills civilian[0], the doctor heals civilian[1].
	victim := civilians[0]
	if err := clients[civilians[1]].send("night_action", map[string]any{"target_id": victim}); err == nil || err.Code != game.CodeNoAction {
		t.Fatalf("civilian night action: %v", err)
	}
	if err := clients[mafia[0]].send("night_action", map[string]any{"target_id": mafia[1]}); err == nil {
		t.Fatal("mafia targeting mafia must fail")
	}
	// Idempotency: the same command id twice is applied once.
	if err := clients[mafia[0]].sendID("dup-1", "night_action", map[string]any{"target_id": victim}); err != nil {
		t.Fatal(err)
	}
	if err := clients[mafia[0]].sendID("dup-1", "night_action", map[string]any{"target_id": victim}); err != nil {
		t.Fatal(err)
	}
	clients[mafia[1]].must("night_action", map[string]any{"target_id": victim})
	clients[doctors[0]].must("night_action", map[string]any{"target_id": civilians[1]})

	day := ows.waitState("day 1", phaseIs(game.PhaseDay))
	last := day.Game.Log[len(day.Game.Log)-1]
	if last.EliminatedID == nil || *last.EliminatedID != victim || last.Detail != nil {
		t.Fatalf("night result: %+v", last)
	}
	if day.Game.RemainingMs <= 0 || day.Game.PhaseEndsAt == nil {
		t.Fatal("timer must be visible")
	}

	// The victim is now an observer and cannot vote.
	ows.must("end_phase", nil)
	for _, c := range clients {
		c.waitState("vote 1", phaseIs(game.PhaseVote))
	}
	if err := clients[victim].send("vote", map[string]any{"target_id": mafia[0]}); err == nil || err.Code != game.CodeNotAlive {
		t.Fatalf("dead vote: %v", err)
	}

	// Day 1: everyone votes mafia[0] (mafia vote for a civilian).
	for uid, c := range clients {
		if uid == victim {
			continue
		}
		target := mafia[0]
		if uid == mafia[0] {
			target = civilians[1]
		}
		c.must("vote", map[string]any{"target_id": target})
	}
	v := ows.waitState("night 2", phaseIs(game.PhaseNight))
	if v.Game.Round != 2 {
		t.Fatalf("round = %d", v.Game.Round)
	}

	// Night 2: the remaining mafia kills civilian[1], healed? doctor heals self.
	clients[mafia[1]].must("night_action", map[string]any{"target_id": civilians[1]})
	clients[doctors[0]].must("night_action", map[string]any{"target_id": doctors[0]})
	ows.waitState("day 2", phaseIs(game.PhaseDay))
	ows.must("end_phase", nil)
	ows.waitState("vote 2", phaseIs(game.PhaseVote))

	// Alive: mafia[1], doctor, civilian[2] -> vote out mafia[1]: town wins.
	alive := []int64{mafia[1], doctors[0], civilians[2]}
	for _, uid := range alive {
		target := mafia[1]
		if uid == mafia[1] {
			target = doctors[0]
		}
		clients[uid].must("vote", map[string]any{"target_id": target})
	}
	for uid, c := range clients {
		fv := c.waitState("game over", func(v game.View) bool { return v.Game != nil && v.Game.Status == game.GameFinished })
		if fv.Game.Winner != game.SideTown {
			t.Fatalf("winner = %s", fv.Game.Winner)
		}
		want := "win"
		if roles[uid] == game.RoleMafia {
			want = "lose"
		}
		if fv.Me.Result != want {
			t.Fatalf("user %d result %s, want %s", uid, fv.Me.Result, want)
		}
		for _, p := range fv.Players {
			if p.Role == game.RoleNone {
				t.Fatal("all roles must be revealed at the end")
			}
		}
	}

	// History is available to each participant, newest first.
	var hist struct {
		Items []game.HistoryRecord `json:"items"`
		Total int                  `json:"total"`
	}
	if c := e.call("GET", "/api/v1/history", users[2].token, nil, &hist); c != 200 || hist.Total != 1 {
		t.Fatalf("history: %d %+v", c, hist)
	}
	h := hist.Items[0]
	if h.Winner != game.SideTown || h.Status != game.GameFinished || len(h.Roster) != 6 || h.Role == "" || h.Result == "" {
		t.Fatalf("history entry: %+v", h)
	}
	var detail game.HistoryRecord
	if c := e.call("GET", fmt.Sprintf("/api/v1/history/%d", h.GameID), users[2].token, nil, &detail); c != 200 || detail.GameID != h.GameID {
		t.Fatalf("history detail: %d", c)
	}
	if detail.Chronicle == nil || len(detail.Chronicle.Entries) == 0 || len(detail.Chronicle.Awards) == 0 {
		t.Fatalf("history must keep the chronicle: %+v", detail.Chronicle)
	}
	var bal game.Balance
	if c := e.call("GET", "/api/v1/balance?players=6", users[2].token, nil, &bal); c != 200 || bal.Players != 6 || len(bal.Options) == 0 {
		t.Fatalf("balance: %d %+v", c, bal)
	}
	played := 0
	for _, o := range bal.Options {
		played += o.Games
	}
	if played < 1 {
		t.Fatalf("finished game must count towards balance stats: %+v", bal.Options)
	}
	if c := e.call("GET", "/api/v1/balance?players=3", users[2].token, nil, nil); c != 422 {
		t.Fatalf("balance for 3 players: %d", c)
	}
	if c := e.call("GET", fmt.Sprintf("/api/v1/history/%d", h.GameID), extra.token, nil, nil); c != 404 {
		t.Fatalf("foreign history: %d", c)
	}

	// After the game users are free to create a new room.
	var active struct{ Room *game.View }
	e.call("GET", "/api/v1/me/active-room", users[2].token, nil, &active)
	if active.Room != nil {
		t.Fatal("finished room must not be active")
	}
	if c := e.call("POST", "/api/v1/rooms", users[2].token, map[string]any{"name": "Новая", "max_players": 5}, nil); c != 201 {
		t.Fatalf("new room after game: %d", c)
	}
}

func TestDisconnectPauseAndRestore(t *testing.T) {
	e := newEnv(t, nil)
	owner := e.register("owner")
	var room game.View
	e.call("POST", "/api/v1/rooms", owner.token, map[string]any{"name": "Owner", "max_players": 5}, &room)
	rc := room.Room.Code
	users := []*user{owner}
	for i := 1; i <= 4; i++ {
		u := e.register(fmt.Sprintf("user%d", i))
		e.call("POST", "/api/v1/rooms/"+rc+"/join", u.token, map[string]string{"name": fmt.Sprintf("Игрок %d", i)}, nil)
		users = append(users, u)
	}
	clients := make([]*wsClient, len(users))
	for i, u := range users {
		clients[i] = u.connect(rc)
	}
	clients[0].waitState("all online", func(v game.View) bool {
		for _, p := range v.Players {
			if !p.Connected {
				return false
			}
		}
		return len(v.Players) == 5
	})
	clients[0].must("start_game", nil)
	clients[0].must("end_phase", nil) // owner skips role confirmation
	clients[0].waitState("night", phaseIs(game.PhaseNight))

	// A player drops: the game pauses, the role and seat are kept.
	clients[3].conn.Close()
	v := clients[0].waitState("paused", func(v game.View) bool {
		return v.Game.Paused && v.Game.PauseReason == game.PausePlayerDisconnected
	})
	for _, p := range v.Players {
		if p.UserID == users[3].id && (p.Connected || !p.Alive) {
			t.Fatal("disconnected player must be marked offline and kept alive")
		}
	}
	if err := clients[1].send("night_action", map[string]any{"target_id": users[2].id}); err == nil {
		t.Fatal("actions must be rejected while paused")
	}

	// The session is restored: same user, same role, no duplicate seat.
	var active struct{ Room *game.View }
	e.call("GET", "/api/v1/me/active-room", users[3].token, nil, &active)
	if active.Room == nil || active.Room.Room.Code != rc || active.Room.Me.Role == "" {
		t.Fatalf("active room: %+v", active.Room)
	}
	// Re-joining the same room is a no-op restore, not a new seat.
	if c := e.call("POST", "/api/v1/rooms/"+rc+"/join", users[3].token, map[string]string{"name": "Другое имя"}, nil); c != 200 {
		t.Fatalf("rejoin by a member: %d", c)
	}
	back := users[3].connect("") // no room code: active room is used
	back.waitState("resumed", func(v game.View) bool { return v.Game != nil && !v.Game.Paused && v.Me.Role == active.Room.Me.Role })
	if len(back.last().Players) != 5 {
		t.Fatal("no duplicate seats")
	}

	// The owner drops: paused until the owner returns.
	clients[0].conn.Close()
	clients[1].waitState("owner pause", func(v game.View) bool { return v.Game.PauseReason == game.PauseOwnerDisconnected })
	if err := clients[1].send("resume", nil); err == nil || err.Code != game.CodeNotOwner {
		t.Fatalf("non-owner resume: %v", err)
	}
	o2 := owner.connect(rc)
	o2.waitState("owner back", func(v game.View) bool { return !v.Game.Paused })

	// Manual pause / resume and abort with confirmation.
	o2.must("pause", nil)
	clients[1].waitState("manual pause", func(v game.View) bool { return v.Game.PauseReason == game.PauseManual })
	o2.must("resume", nil)
	if err := o2.send("finish_game", map[string]any{"confirm": false}); err == nil || err.Code != game.CodeConfirmRequired {
		t.Fatalf("finish without confirm: %v", err)
	}
	o2.must("finish_game", map[string]any{"confirm": true})
	fv := clients[1].waitState("aborted", func(v game.View) bool { return v.Game.Status == game.GameAborted })
	if fv.Me.Result != "aborted" {
		t.Fatalf("result = %s", fv.Me.Result)
	}
	var hist struct{ Items []game.HistoryRecord }
	e.call("GET", "/api/v1/history", owner.token, nil, &hist)
	if len(hist.Items) != 1 || hist.Items[0].Status != game.GameAborted {
		t.Fatalf("history: %+v", hist.Items)
	}
}

func TestTimerResolvesPhase(t *testing.T) {
	e := newEnv(t, nil)
	owner := e.register("owner")
	var room game.View
	e.call("POST", "/api/v1/rooms", owner.token, map[string]any{"name": "Owner", "max_players": 5, "mode": "host"}, &room)
	rc := room.Room.Code
	clients := []*wsClient{owner.connect(rc)}
	for i := 1; i <= 5; i++ {
		u := e.register(fmt.Sprintf("user%d", i))
		e.call("POST", "/api/v1/rooms/"+rc+"/join", u.token, map[string]string{"name": fmt.Sprintf("Игрок %d", i)}, nil)
		clients = append(clients, u.connect(rc))
	}
	clients[0].waitState("all", func(v game.View) bool { return len(v.Players) == 6 })
	clients[0].must("start_game", nil)
	clients[0].must("end_phase", nil)
	clients[0].waitState("night", phaseIs(game.PhaseNight))

	// Shrink the running deadline to make the timer fire quickly.
	rm, _ := e.hub.Get(rc)
	shortenDeadline(t, rm)
	v := clients[0].waitState("day by timer", phaseIs(game.PhaseDay))
	if v.Game.Log[0].Type != "night_result" || v.Game.Log[0].Detail == nil {
		t.Fatalf("host must see night details: %+v", v.Game.Log)
	}
	if err := clients[0].send("vote", map[string]any{"target_id": 2}); err == nil || err.Code != game.CodeNotPlayer && err.Code != game.CodeWrongPhase {
		t.Fatalf("host vote: %v", err)
	}
}

func shortenDeadline(t *testing.T, rm *hub.Room) {
	t.Helper()
	rm.ExpirePhaseIn(100 * time.Millisecond)
}

func TestRestoreAfterRestart(t *testing.T) {
	st := testStore(t)
	e := newEnv(t, st)
	owner := e.register("owner")
	var room game.View
	e.call("POST", "/api/v1/rooms", owner.token, map[string]any{"name": "Owner", "max_players": 5}, &room)
	rc := room.Room.Code
	users := []*user{owner}
	for i := 1; i <= 4; i++ {
		u := e.register(fmt.Sprintf("user%d", i))
		e.call("POST", "/api/v1/rooms/"+rc+"/join", u.token, map[string]string{"name": fmt.Sprintf("Игрок %d", i)}, nil)
		users = append(users, u)
	}
	var clients []*wsClient
	for _, u := range users {
		clients = append(clients, u.connect(rc))
	}
	clients[0].waitState("all online", func(v game.View) bool {
		for _, p := range v.Players {
			if !p.Connected {
				return false
			}
		}
		return true
	})
	clients[0].must("start_game", nil)
	clients[0].must("end_phase", nil)
	before := clients[1].waitState("night", phaseIs(game.PhaseNight))

	// "Restart": a brand new hub and server over the same storage.
	e.hub.Shutdown()
	e.srv.Close()
	e2 := newEnv(t, st)
	e2.suffix = e.suffix
	if err := e2.hub.Restore(context.Background()); err != nil {
		t.Fatal(err)
	}
	u1 := &user{e: e2, token: users[1].token, id: users[1].id}
	c1 := u1.connect(rc)
	v := c1.waitState("restored", func(v game.View) bool { return v.Game != nil })
	if v.Me.Role != before.Me.Role || v.Game.Phase != game.PhaseNight || !v.Game.Paused || v.Game.PauseReason != game.PauseOwnerDisconnected {
		t.Fatalf("restored state: role %s/%s phase %s paused %v %s", v.Me.Role, before.Me.Role, v.Game.Phase, v.Game.Paused, v.Game.PauseReason)
	}
	// Everyone comes back: the game continues where it stopped.
	all := []*wsClient{c1}
	for i, u := range users {
		if i == 1 {
			continue
		}
		all = append(all, (&user{e: e2, token: u.token, id: u.id}).connect(rc))
	}
	c1.waitState("resumed after restart", phaseIs(game.PhaseNight))
}
