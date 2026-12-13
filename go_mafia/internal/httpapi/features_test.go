package httpapi

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gomafia/server/internal/game"
	"github.com/gomafia/server/internal/store"
)

func (e *env) guest() *user {
	e.t.Helper()
	var resp struct {
		Token     string     `json:"token"`
		ExpiresAt time.Time  `json:"expires_at"`
		User      store.User `json:"user"`
	}
	if c := e.call("POST", "/api/v1/auth/guest", "", nil, &resp); c != 201 || !resp.User.IsGuest || resp.Token == "" {
		e.t.Fatalf("guest: %d %+v", c, resp)
	}
	if time.Until(resp.ExpiresAt) < 300*24*time.Hour {
		e.t.Fatalf("guest token must be long-lived, expires %v", resp.ExpiresAt)
	}
	return &user{e: e, token: resp.Token, id: resp.User.ID}
}

func TestGuestSessionAndUpgrade(t *testing.T) {
	e := newEnv(t, nil)
	g := e.guest()
	var me struct{ User store.User }
	if c := e.call("GET", "/api/v1/me", g.token, nil, &me); c != 200 || me.User.ID != g.id || !me.User.IsGuest {
		t.Fatalf("guest me: %d %+v", c, me)
	}
	// A guest plays a game (history must survive the upgrade).
	var room game.View
	if c := e.call("POST", "/api/v1/rooms", g.token, map[string]any{"name": "Гость", "max_players": 5}, &room); c != 201 {
		t.Fatalf("guest room: %d", c)
	}
	if !strings.HasPrefix(room.Room.InviteURL, "mafia://join/") || !strings.HasSuffix(room.Room.InviteURL, room.Room.Code) {
		t.Fatalf("invite url: %q", room.Room.InviteURL)
	}
	// Refresh keeps the same account.
	var ref struct {
		Token string
		User  store.User
	}
	if c := e.call("POST", "/api/v1/auth/refresh", g.token, nil, &ref); c != 200 || ref.User.ID != g.id {
		t.Fatalf("refresh: %d", c)
	}
	// Attach credentials.
	name := "guest_" + e.suffix
	var errResp apiErr
	if c := e.call("POST", "/api/v1/auth/upgrade", g.token, map[string]string{"username": "x", "password": "secret123"}, &errResp); c != 422 || errResp.Error.Field != "username" {
		t.Fatalf("bad upgrade: %d %+v", c, errResp)
	}
	var up struct {
		Token string
		User  store.User
	}
	if c := e.call("POST", "/api/v1/auth/upgrade", g.token, map[string]string{"username": name, "password": "secret123"}, &up); c != 200 || up.User.ID != g.id || up.User.IsGuest {
		t.Fatalf("upgrade: %d %+v", c, up)
	}
	if c := e.call("POST", "/api/v1/auth/upgrade", up.Token, map[string]string{"username": name + "2", "password": "secret123"}, &errResp); c == 200 {
		t.Fatal("second upgrade must fail")
	}
	var login struct{ User store.User }
	if c := e.call("POST", "/api/v1/auth/login", "", map[string]string{"username": name, "password": "secret123"}, &login); c != 200 || login.User.ID != g.id {
		t.Fatalf("login after upgrade: %d", c)
	}
	// The active room is still there after logging in on "another phone".
	var active struct{ Room *game.View }
	e.call("GET", "/api/v1/me/active-room", up.Token, nil, &active)
	if active.Room == nil || active.Room.Room.Code != room.Room.Code {
		t.Fatal("room lost after upgrade")
	}
}

// playQuickGame plays a 5-player game where town wins on day 1.
func playQuickGame(t *testing.T, e *env, owner *user, players []*user, rc string, clients map[int64]*wsClient) {
	t.Helper()
	ows := clients[owner.id]
	ows.waitState("all online", func(v game.View) bool {
		if v.Room.Status != game.RoomLobby || len(v.Players) != 5 {
			return false
		}
		for _, p := range v.Players {
			if !p.Connected {
				return false
			}
		}
		return true
	})
	ows.must("start_game", nil)
	roles := map[int64]game.Role{}
	for uid, c := range clients {
		v := c.waitState("reveal", func(v game.View) bool { return v.Game != nil && v.Game.Phase == game.PhaseRoleReveal })
		roles[uid] = v.Me.Role
	}
	ows.must("end_phase", nil) // -> night
	ows.waitState("night", phaseIs(game.PhaseNight))
	ows.must("end_phase", nil) // nobody acted -> day
	ows.waitState("day", phaseIs(game.PhaseDay))
	ows.must("end_phase", nil) // -> vote
	for _, c := range clients {
		c.waitState("vote", phaseIs(game.PhaseVote))
	}
	var mafia int64
	for uid, r := range roles {
		if r == game.RoleMafia {
			mafia = uid
		}
	}
	for uid, c := range clients {
		target := mafia
		if uid == mafia {
			for other := range clients {
				if other != mafia {
					target = other
					break
				}
			}
		}
		c.must("vote", map[string]any{"target_id": target})
	}
	ows.waitState("finished", func(v game.View) bool { return v.Game != nil && v.Game.Status == game.GameFinished })
}

func TestRematchAndStats(t *testing.T) {
	e := newEnv(t, nil)
	owner := e.register("owner")
	var room game.View
	e.call("POST", "/api/v1/rooms", owner.token, map[string]any{"name": "Owner", "max_players": 5, "settings": map[string]any{"mafia_count": 1}}, &room)
	rc := room.Room.Code
	players := []*user{}
	clients := map[int64]*wsClient{owner.id: owner.connect(rc)}
	for i := 1; i <= 4; i++ {
		u := e.register(fmt.Sprintf("user%d", i))
		e.call("POST", "/api/v1/rooms/"+rc+"/join", u.token, map[string]string{"name": fmt.Sprintf("Игрок %d", i)}, nil)
		players = append(players, u)
		clients[u.id] = u.connect(rc)
	}
	playQuickGame(t, e, owner, players, rc, clients)

	v := clients[owner.id].last()
	if !v.Room.CanRematch || clients[players[0].id].last().Room.CanRematch {
		t.Fatal("only the owner can rematch")
	}
	// One player leaves for another room before the rematch.
	deserter := players[3]
	if c := e.call("POST", "/api/v1/rooms", deserter.token, map[string]any{"name": "Сбежал", "max_players": 5}, nil); c != 201 {
		t.Fatalf("deserter room: %d", c)
	}
	if c := e.call("POST", "/api/v1/rooms/"+rc+"/rematch", players[0].token, nil, nil); c != 403 {
		t.Fatalf("non-owner rematch: %d", c)
	}
	var lobby game.View
	if c := e.call("POST", "/api/v1/rooms/"+rc+"/rematch", owner.token, nil, &lobby); c != 200 {
		t.Fatalf("rematch: %d", c)
	}
	if lobby.Room.Status != game.RoomLobby || len(lobby.Players) != 4 || lobby.Room.Code != rc {
		t.Fatalf("rematch lobby: %+v", lobby.Room)
	}
	clients[deserter.id].waitFor("deserter notified", func() bool { return clients[deserter.id].closed })
	delete(clients, deserter.id)
	for _, c := range clients {
		c.waitState("back in lobby", func(v game.View) bool { return v.Room.Status == game.RoomLobby && v.Game == nil })
	}
	// A newcomer takes the free seat and the company plays game #2.
	newbie := e.register("newbie")
	if c := e.call("POST", "/api/v1/rooms/"+rc+"/join", newbie.token, map[string]string{"name": "Новичок"}, nil); c != 200 {
		t.Fatalf("newbie join: %d", c)
	}
	clients[newbie.id] = newbie.connect(rc)
	playQuickGame(t, e, owner, nil, rc, clients)

	var hist struct{ Items []game.HistoryRecord }
	e.call("GET", "/api/v1/history", players[0].token, nil, &hist)
	if len(hist.Items) != 2 || hist.Items[0].GameID == hist.Items[1].GameID {
		t.Fatalf("two separate games expected: %+v", hist.Items)
	}
	var st game.Stats
	if c := e.call("GET", "/api/v1/me/stats", players[0].token, nil, &st); c != 200 || st.GamesPlayed != 2 || st.Finished != 2 {
		t.Fatalf("stats: %d %+v", c, st)
	}
	if st.Title == "" || st.LastPlayedAt == nil {
		t.Fatalf("stats fields: %+v", st)
	}
}

func TestRateLimitIgnoresSpoofedForwardedFor(t *testing.T) {
	if got := clientIP(&http.Request{RemoteAddr: "1.2.3.4:5555", Header: http.Header{"X-Forwarded-For": {"9.9.9.9"}}}, false); got != "1.2.3.4" {
		t.Fatalf("spoofed header trusted: %s", got)
	}
	if got := clientIP(&http.Request{RemoteAddr: "172.18.0.1:5555", Header: http.Header{"X-Forwarded-For": {"9.9.9.9, 5.6.7.8"}}}, true); got != "5.6.7.8" {
		t.Fatalf("behind proxy: %s", got)
	}
	l := newRateLimiter(3, time.Minute)
	for i := 0; i < 3; i++ {
		if !l.allow("a") {
			t.Fatal("under the limit")
		}
	}
	if l.allow("a") || !l.allow("b") {
		t.Fatal("limiter is per key")
	}
}

// TestLoad12PlayersAndHost checks NFR-LOAD-01/NFR-PERF-01/02: a room of 12
// players and a host, 20 sequential actions, every ack and the resulting
// state on all 13 clients within 2 seconds.
func TestLoad12PlayersAndHost(t *testing.T) {
	e := newEnv(t, nil)
	host := e.register("host")
	var room game.View
	e.call("POST", "/api/v1/rooms", host.token, map[string]any{
		"name": "Ведущий", "mode": "host", "max_players": 12,
		"settings": map[string]any{"mafia_count": 3, "doctor_count": 2},
	}, &room)
	rc := room.Room.Code
	clients := map[int64]*wsClient{host.id: host.connect(rc)}
	var ids []int64
	for i := 1; i <= 12; i++ {
		u := e.register(fmt.Sprintf("load%d", i))
		e.call("POST", "/api/v1/rooms/"+rc+"/join", u.token, map[string]string{"name": fmt.Sprintf("Игрок %02d", i)}, nil)
		clients[u.id] = u.connect(rc)
		ids = append(ids, u.id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	hc := clients[host.id]
	hc.waitState("13 online", func(v game.View) bool {
		n := 0
		for _, p := range v.Players {
			if p.Connected {
				n++
			}
		}
		return n == 13
	})
	hc.must("start_game", nil)
	hc.must("end_phase", nil) // -> night
	hc.must("end_phase", nil) // -> day
	hc.must("end_phase", nil) // -> vote
	for _, c := range clients {
		c.waitState("vote", phaseIs(game.PhaseVote))
	}

	var worstAck, worstSync time.Duration
	// 20 sequential actions: 11 of 12 players vote and change their votes,
	// so the round stays open until the end of the measurement.
	for i := 0; i < 20; i++ {
		voter := ids[i%11]
		target := ids[(i+1+i/11)%12]
		if target == voter {
			target = ids[11]
		}
		c := clients[voter]
		start := time.Now()
		if err := c.send("vote", map[string]any{"target_id": target}); err != nil {
			t.Fatalf("vote %d: %v", i, err)
		}
		if d := time.Since(start); d > worstAck {
			worstAck = d
		}
		// Every client must receive the resulting state (public vote count).
		want := min(i+1, 11)
		for _, other := range clients {
			other.waitState("sync", func(v game.View) bool { return v.Game != nil && v.Game.ActedCount >= want })
		}
		if d := time.Since(start); d > worstSync {
			worstSync = d
		}
	}
	if v := hc.last(); v.Game.Phase != game.PhaseVote || v.Game.ActedCount != 11 {
		t.Fatalf("expected an open vote with 11 voters, got %s/%d", v.Game.Phase, v.Game.ActedCount)
	}
	t.Logf("20 actions: worst ack %v, worst command-to-all-13-clients %v", worstAck, worstSync)
	if worstAck > 2*time.Second || worstSync > 2*time.Second {
		t.Fatalf("too slow: ack %v, sync %v", worstAck, worstSync)
	}
	// All 13 clients agree on the public state.
	ref := hc.last()
	for uid, c := range clients {
		v := c.last()
		if v.Game.Phase != ref.Game.Phase || v.Game.Round != ref.Game.Round || v.Game.ActedCount != ref.Game.ActedCount ||
			len(v.Players) != len(ref.Players) || !v.Game.PhaseEndsAt.Equal(*ref.Game.PhaseEndsAt) {
			t.Fatalf("client %d diverged", uid)
		}
	}
}

// Night actions must not produce any frame for players who cannot see them:
// frame timing or a global version counter would reveal who is acting.
func TestNightActionsSendNoFramesToOutsiders(t *testing.T) {
	e := newEnv(t, nil)
	owner := e.register("owner")
	var room game.View
	e.call("POST", "/api/v1/rooms", owner.token, map[string]any{"name": "Owner", "max_players": 6, "settings": map[string]any{"mafia_count": 2}}, &room)
	rc := room.Room.Code
	clients := map[int64]*wsClient{owner.id: owner.connect(rc)}
	for i := 1; i <= 5; i++ {
		u := e.register(fmt.Sprintf("user%d", i))
		e.call("POST", "/api/v1/rooms/"+rc+"/join", u.token, map[string]string{"name": fmt.Sprintf("Игрок %d", i)}, nil)
		clients[u.id] = u.connect(rc)
	}
	ows := clients[owner.id]
	ows.waitState("6 online", func(v game.View) bool {
		n := 0
		for _, p := range v.Players {
			if p.Connected {
				n++
			}
		}
		return n == 6
	})
	ows.must("start_game", nil)
	ows.must("end_phase", nil)
	roles := map[int64]game.Role{}
	for uid, c := range clients {
		roles[uid] = c.waitState("night", phaseIs(game.PhaseNight)).Me.Role
	}
	var mafia, doctors, town []int64
	for uid, r := range roles {
		switch r {
		case game.RoleMafia:
			mafia = append(mafia, uid)
		case game.RoleDoctor:
			doctors = append(doctors, uid)
		default:
			town = append(town, uid)
		}
	}
	frames := func(uid int64) int {
		c := clients[uid]
		c.mu.Lock()
		defer c.mu.Unlock()
		return len(c.states)
	}
	time.Sleep(100 * time.Millisecond)
	before := map[int64]int{}
	for uid := range clients {
		before[uid] = frames(uid)
	}
	ver := clients[town[0]].last().Room.Version
	clients[mafia[0]].must("night_action", map[string]any{"target_id": town[0]})
	clients[mafia[0]].must("night_action", map[string]any{"target_id": town[1]}) // change of mind
	clients[doctors[0]].must("night_action", map[string]any{"target_id": town[1]})
	clients[mafia[1]].waitState("ally sees the pick", func(v game.View) bool { return v.Game.MafiaTargets[mafia[0]] == town[1] })
	time.Sleep(150 * time.Millisecond)
	for _, uid := range town {
		if frames(uid) != before[uid] {
			t.Fatalf("civilian %d received %d frames during secret actions", uid, frames(uid)-before[uid])
		}
	}
	if v := clients[town[0]].last().Room.Version; v != ver {
		t.Fatalf("civilian version moved %d -> %d", ver, v)
	}
	// The last required action ends the night: now everybody gets a frame.
	clients[mafia[1]].must("night_action", map[string]any{"target_id": town[1]})
	for _, uid := range town {
		clients[uid].waitState("day", phaseIs(game.PhaseDay))
	}
}

func TestAbandonedGameIsAborted(t *testing.T) {
	e := newEnv(t, nil)
	owner := e.register("owner")
	var room game.View
	e.call("POST", "/api/v1/rooms", owner.token, map[string]any{"name": "Owner", "max_players": 5}, &room)
	rc := room.Room.Code
	clients := []*wsClient{owner.connect(rc)}
	var players []*user
	for i := 1; i <= 4; i++ {
		u := e.register(fmt.Sprintf("user%d", i))
		e.call("POST", "/api/v1/rooms/"+rc+"/join", u.token, map[string]string{"name": fmt.Sprintf("Игрок %d", i)}, nil)
		players = append(players, u)
		clients = append(clients, u.connect(rc))
	}
	clients[0].waitState("all", func(v game.View) bool { return len(v.Players) == 5 })
	clients[0].must("start_game", nil)
	clients[0].conn.Close()
	clients[1].waitState("owner pause", func(v game.View) bool { return v.Game != nil && v.Game.PauseReason == game.PauseOwnerDisconnected })
	var errResp apiErr
	if c := e.call("POST", "/api/v1/rooms", players[0].token, map[string]any{"name": "Новая", "max_players": 5}, &errResp); c != 409 {
		t.Fatalf("player must still be in the game: %d", c)
	}
	e.hub.Sweep(context.Background()) // too early: nothing happens
	if clients[1].last().Game.Status != game.GameActive {
		t.Fatal("aborted too early")
	}
	e.hub.SetOwnerAbandonTTL(0)
	e.hub.Sweep(context.Background())
	v := clients[1].waitState("aborted", func(v game.View) bool { return v.Game.Status == game.GameAborted })
	if v.Me.Result != "aborted" {
		t.Fatalf("result %s", v.Me.Result)
	}
	if c := e.call("POST", "/api/v1/rooms", players[0].token, map[string]any{"name": "Новая", "max_players": 5}, nil); c != 201 {
		t.Fatalf("player must be free after abort: %d", c)
	}
}
