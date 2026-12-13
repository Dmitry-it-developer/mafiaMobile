package hub

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/gomafia/server/internal/game"
	"github.com/gomafia/server/internal/store"
)

var errNoChange = game.ErrNoChange

// Room is the live actor of one room. All state access goes through mu, so
// commands of a room are processed strictly one after another.
type Room struct {
	hub  *Hub
	code string

	mu         sync.Mutex
	state      *game.Room
	clients    map[int64]map[*Client]struct{}
	conns      map[int64]int
	discTimers map[int64]*time.Timer
	timer      *time.Timer
	dedup      map[int64]*dedupCache
	// Per-viewer delivery: a viewer only gets a frame when *their* view
	// changed, and room.version is a per-viewer counter. Otherwise frame
	// timing and a global version would leak secret night actions.
	lastSent   map[int64][]byte
	seq        map[int64]int64
	lastActive time.Time
	closed     bool
}

func newRoom(h *Hub, st *game.Room) *Room {
	return &Room{
		hub:        h,
		code:       st.Code,
		state:      st,
		clients:    map[int64]map[*Client]struct{}{},
		conns:      map[int64]int{},
		discTimers: map[int64]*time.Timer{},
		dedup:      map[int64]*dedupCache{},
		lastSent:   map[int64][]byte{},
		seq:        map[int64]int64{},
		lastActive: h.now(),
	}
}

func (rm *Room) Code() string { return rm.code }

// View returns the personalized state for uid.
func (rm *Room) View(uid int64) (game.View, error) {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	v, ok := rm.viewLocked(uid, rm.hub.now())
	if !ok {
		return game.View{}, game.ErrNotMember
	}
	return v, nil
}

func (rm *Room) viewLocked(uid int64, now time.Time) (game.View, bool) {
	v, ok := rm.state.ViewFor(uid, now)
	if ok {
		v.Room.InviteURL = rm.hub.inviteURL(rm.code)
		v.Room.Version = rm.seq[uid]
	}
	return v, ok
}

// fingerprint is the view without the fields that change by themselves
// (clock, countdown, per-viewer counter).
func fingerprint(v game.View) []byte {
	v.ServerTime = time.Time{}
	v.Room.Version = 0
	if v.Game != nil {
		g := *v.Game
		g.RemainingMs = 0
		if g.Paused {
			g.PhaseEndsAt = nil
		}
		v.Game = &g
	}
	b, _ := json.Marshal(v)
	return b
}

// stateFor builds the view for uid, bumping the viewer's version when the
// view differs from the last one sent. changed reports that difference.
func (rm *Room) stateFor(uid int64, now time.Time) (v game.View, changed, ok bool) {
	v, ok = rm.state.ViewFor(uid, now)
	if !ok {
		return v, false, false
	}
	fp := fingerprint(v)
	if !bytes.Equal(fp, rm.lastSent[uid]) {
		rm.lastSent[uid] = fp
		rm.seq[uid]++
		changed = true
	}
	v.Room.InviteURL = rm.hub.inviteURL(rm.code)
	v.Room.Version = rm.seq[uid]
	return v, changed, true
}

// IsMember reports whether uid has a seat in the room.
func (rm *Room) IsMember(uid int64) bool {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	return rm.state.Member(uid) != nil
}

// ---------------------------------------------------------------- commands

type targetPayload struct {
	TargetID int64 `json:"target_id"`
}
type userPayload struct {
	UserID int64 `json:"user_id"`
}
type namePayload struct {
	Name string `json:"name"`
}
type finishPayload struct {
	Confirm bool `json:"confirm"`
}

func decode(raw json.RawMessage, v any) error {
	if len(raw) == 0 || string(raw) == "null" {
		raw = []byte("{}")
	}
	if err := json.Unmarshal(raw, v); err != nil {
		return &game.Error{Code: game.CodeBadRequest, Message: "Некорректные данные команды"}
	}
	return nil
}

// Exec runs a command from uid. Commands with an ID are idempotent: a
// repeated ID returns the first result without applying the command again.
func (rm *Room) Exec(ctx context.Context, uid int64, cmd Command) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	if cmd.ID != "" {
		if res, ok := rm.dedupFor(uid).get(cmd.ID); ok {
			return res
		}
	}
	err := rm.execLocked(ctx, uid, cmd)
	if cmd.ID != "" && !game.IsCode(err, game.CodeInternal) {
		rm.dedupFor(uid).put(cmd.ID, err)
	}
	return err
}

func (rm *Room) execLocked(ctx context.Context, uid int64, cmd Command) error {
	if rm.closed {
		return game.ErrRoomNotFound
	}
	rm.lastActive = rm.hub.now()
	var fn func(r *game.Room, now time.Time) error
	removed := ""
	switch cmd.Type {
	case "join":
		var p namePayload
		if err := decode(cmd.Payload, &p); err != nil {
			return err
		}
		fn = func(r *game.Room, now time.Time) error { return r.Join(uid, p.Name, now) }
	case "leave":
		removed = "left"
		fn = func(r *game.Room, now time.Time) error { return r.Leave(uid) }
	case "kick":
		var p userPayload
		if err := decode(cmd.Payload, &p); err != nil {
			return err
		}
		removed = "kicked"
		fn = func(r *game.Room, now time.Time) error { return r.Kick(uid, p.UserID) }
	case "rename":
		var p namePayload
		if err := decode(cmd.Payload, &p); err != nil {
			return err
		}
		fn = func(r *game.Room, now time.Time) error { return r.Rename(uid, p.Name) }
	case "update_settings":
		var p game.SettingsPatch
		if err := decode(cmd.Payload, &p); err != nil {
			return err
		}
		fn = func(r *game.Room, now time.Time) error { return r.UpdateSettings(uid, p) }
	case "start_game":
		fn = func(r *game.Room, now time.Time) error {
			rm.hub.rngMu.Lock()
			defer rm.hub.rngMu.Unlock()
			return r.Start(uid, rm.hub.rng, now)
		}
	case "confirm_role":
		fn = func(r *game.Room, now time.Time) error { return r.ConfirmRole(uid, now) }
	case "night_action":
		var p targetPayload
		if err := decode(cmd.Payload, &p); err != nil {
			return err
		}
		fn = func(r *game.Room, now time.Time) error { return r.NightAction(uid, p.TargetID, now) }
	case "vote":
		var p targetPayload
		if err := decode(cmd.Payload, &p); err != nil {
			return err
		}
		fn = func(r *game.Room, now time.Time) error { return r.Vote(uid, p.TargetID, now) }
	case "suspect":
		var p targetPayload
		if err := decode(cmd.Payload, &p); err != nil {
			return err
		}
		fn = func(r *game.Room, now time.Time) error { return r.Suspect(uid, p.TargetID) }
	case "end_phase":
		fn = func(r *game.Room, now time.Time) error { return r.EndPhase(uid, now) }
	case "pause":
		fn = func(r *game.Room, now time.Time) error { return r.Pause(uid, now) }
	case "resume":
		fn = func(r *game.Room, now time.Time) error { return r.Resume(uid, now) }
	case "rematch":
		removed = "left"
		uids := make([]int64, 0, len(rm.state.Members))
		online := map[int64]bool{}
		for _, m := range rm.state.Members {
			uids = append(uids, m.UserID)
			online[m.UserID] = rm.conns[m.UserID] > 0
		}
		busy := rm.hub.busyElsewhere(rm, uids)
		fn = func(r *game.Room, now time.Time) error { return r.Rematch(uid, online, busy) }
	case "finish_game":
		var p finishPayload
		if err := decode(cmd.Payload, &p); err != nil {
			return err
		}
		fn = func(r *game.Room, now time.Time) error { return r.Finish(uid, p.Confirm, now) }
	default:
		return &game.Error{Code: game.CodeUnknownCommand, Message: "Неизвестная команда: " + cmd.Type}
	}
	if cmd.Type != "join" && rm.state.Member(uid) == nil {
		return game.ErrNotMember
	}
	return rm.mutateLocked(ctx, fn, removed)
}

// mutateLocked applies fn to the state, persists the result and notifies
// clients. If fn or persistence fails, the state is rolled back.
func (rm *Room) mutateLocked(ctx context.Context, fn func(*game.Room, time.Time) error, removedEvent string) error {
	before, err := json.Marshal(rm.state)
	if err != nil {
		return internalErr()
	}
	prevMembers := map[int64]bool{}
	for _, m := range rm.state.Members {
		prevMembers[m.UserID] = true
	}
	prevStatus := rm.state.Status
	now := rm.hub.now()

	if err := fn(rm.state, now); err != nil {
		rm.restore(before)
		if errors.Is(err, errNoChange) {
			return nil
		}
		return err
	}
	rm.state.Version++
	// Never hold the room lock on a stalled database forever.
	saveCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	err = rm.hub.store.SaveRoom(saveCtx, rm.state)
	cancel()
	if err != nil {
		rm.restore(before)
		if errors.Is(err, store.ErrUserInOtherRoom) {
			return alreadyInRoom("")
		}
		if errors.Is(err, store.ErrNameConflict) {
			return game.ErrNameTaken
		}
		rm.hub.log.Error("save room", "code", rm.code, "err", err)
		return internalErr()
	}
	rm.afterChange(prevMembers, prevStatus, removedEvent, now)
	return nil
}

func internalErr() *game.Error {
	return &game.Error{Code: game.CodeInternal, Message: "Внутренняя ошибка сервера, попробуйте ещё раз"}
}

func (rm *Room) restore(snapshot []byte) {
	var r game.Room
	if err := json.Unmarshal(snapshot, &r); err != nil {
		rm.hub.log.Error("restore snapshot", "code", rm.code, "err", err)
		return
	}
	rm.state = &r
}

func (rm *Room) afterChange(prevMembers map[int64]bool, prevStatus game.RoomStatus, removedEvent string, now time.Time) {
	st := rm.state
	// Members removed by kick/leave get a notice and are disconnected.
	for uid := range prevMembers {
		if st.Member(uid) != nil {
			continue
		}
		rm.hub.setMembership(uid, rm, false)
		msg := "Вы покинули комнату"
		if reopenedFrom(prevStatus, st.Status) {
			msg = "Реванш начался без вас: вы уже в другой комнате"
		}
		if removedEvent == "kicked" {
			msg = "Создатель исключил вас из комнаты"
		}
		rm.closeUserClients(uid, Envelope{Type: removedEvent, Payload: map[string]string{"room_code": rm.code, "message": msg}})
		delete(rm.dedup, uid)
		delete(rm.lastSent, uid)
		if t := rm.discTimers[uid]; t != nil {
			t.Stop()
			delete(rm.discTimers, uid)
		}
	}
	reopened := st.IsActive() && prevStatus != game.RoomLobby && prevStatus != game.RoomPlaying
	for _, m := range st.Members {
		if !prevMembers[m.UserID] || reopened {
			rm.hub.setMembership(m.UserID, rm, st.IsActive())
		}
	}
	if !st.IsActive() && prevStatus != st.Status {
		for _, m := range st.Members {
			rm.hub.setMembership(m.UserID, rm, false)
		}
		for _, t := range rm.discTimers {
			t.Stop()
		}
		rm.discTimers = map[int64]*time.Timer{}
	}
	rm.reschedule()
	if st.Status == game.RoomClosed {
		for uid := range rm.clients {
			rm.closeUserClients(uid, Envelope{Type: "room_closed", Payload: map[string]string{"room_code": rm.code, "message": "Создатель закрыл комнату"}})
		}
		return
	}
	rm.broadcastLocked(now)
}

func (rm *Room) closeUserClients(uid int64, env Envelope) {
	for c := range rm.clients[uid] {
		c.send(env, true)
	}
	delete(rm.clients, uid)
	delete(rm.conns, uid)
}

func (rm *Room) broadcastLocked(now time.Time) {
	for uid, cs := range rm.clients {
		if len(cs) == 0 {
			continue
		}
		v, changed, ok := rm.stateFor(uid, now)
		if !ok || !changed {
			continue
		}
		env := Envelope{Type: "state", Payload: v}
		for c := range cs {
			c.Send(env)
		}
	}
}

// ---------------------------------------------------------------- timers

func (rm *Room) reschedule() {
	if rm.timer != nil {
		rm.timer.Stop()
		rm.timer = nil
	}
	if rm.closed {
		return
	}
	d, ok := rm.state.NextDeadline()
	if !ok {
		return
	}
	delay := d.Sub(rm.hub.now())
	if delay < 0 {
		delay = 0
	}
	rm.timer = time.AfterFunc(delay+5*time.Millisecond, rm.onTimer)
}

func (rm *Room) onTimer() {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	if rm.closed {
		return
	}
	err := rm.mutateLocked(context.Background(), func(r *game.Room, now time.Time) error {
		if !r.Tick(now) {
			return errNoChange
		}
		return nil
	}, "")
	if err != nil {
		// Persistence failed: retry shortly; the phase stays unresolved.
		rm.timer = time.AfterFunc(2*time.Second, rm.onTimer)
		return
	}
	rm.reschedule()
}

// ---------------------------------------------------------------- connections

// Attach registers a socket of uid. The first socket marks the user online.
func (rm *Room) Attach(c *Client) error {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	if rm.closed {
		return game.ErrRoomNotFound
	}
	m := rm.state.Member(c.UserID)
	if m == nil {
		return game.ErrNotMember
	}
	if rm.clients[c.UserID] == nil {
		rm.clients[c.UserID] = map[*Client]struct{}{}
	}
	rm.clients[c.UserID][c] = struct{}{}
	rm.conns[c.UserID]++
	rm.lastActive = rm.hub.now()
	if t := rm.discTimers[c.UserID]; t != nil {
		t.Stop()
		delete(rm.discTimers, c.UserID)
	}
	if !m.Connected && rm.state.IsActive() {
		uid := c.UserID
		if err := rm.mutateLocked(context.Background(), func(r *game.Room, now time.Time) error {
			r.SetConnected(uid, true, now)
			return nil
		}, ""); err == nil {
			return nil // broadcast already delivered the state to c
		}
	}
	rm.sendStateLocked(c)
	return nil
}

// Detach unregisters a socket. When the last socket of a user is gone for
// longer than the grace period, the user is marked offline.
func (rm *Room) Detach(c *Client) {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	cs := rm.clients[c.UserID]
	if _, ok := cs[c]; !ok {
		return
	}
	delete(cs, c)
	rm.conns[c.UserID]--
	rm.lastActive = rm.hub.now()
	if rm.conns[c.UserID] > 0 {
		return
	}
	delete(rm.clients, c.UserID)
	delete(rm.conns, c.UserID)
	if rm.closed || !rm.state.IsActive() {
		return
	}
	uid := c.UserID
	if t := rm.discTimers[uid]; t != nil {
		t.Stop()
	}
	rm.discTimers[uid] = time.AfterFunc(rm.hub.cfg.DisconnectGrace, func() { rm.markOffline(uid) })
}

// markOffline marks uid as disconnected if they still have no sockets. If
// the change cannot be saved, it is retried: a ghost "online" player would
// block the phase from completing and skip the disconnect pause.
func (rm *Room) markOffline(uid int64) {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	delete(rm.discTimers, uid)
	if rm.closed || rm.conns[uid] > 0 {
		return
	}
	m := rm.state.Member(uid)
	if m == nil || !m.Connected || !rm.state.IsActive() {
		return
	}
	err := rm.mutateLocked(context.Background(), func(r *game.Room, now time.Time) error {
		r.SetConnected(uid, false, now)
		return nil
	}, "")
	if err != nil {
		rm.discTimers[uid] = time.AfterFunc(2*time.Second, func() { rm.markOffline(uid) })
	}
}

// SendState pushes the current state to one client (used for "sync").
func (rm *Room) SendState(c *Client) {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	rm.sendStateLocked(c)
}

func (rm *Room) sendStateLocked(c *Client) {
	if v, _, ok := rm.stateFor(c.UserID, rm.hub.now()); ok {
		c.Send(Envelope{Type: "state", Payload: v})
	}
}

// collectable reports whether the room can be dropped from memory. Idle
// lobbies are closed.
func (rm *Room) collectable(ctx context.Context, now time.Time) bool {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	hasClients := len(rm.clients) > 0
	switch rm.state.Status {
	case game.RoomFinished, game.RoomClosed:
		if hasClients || now.Sub(rm.lastActive) < rm.hub.cfg.FinishedTTL {
			return false
		}
		rm.closed = true
		if rm.timer != nil {
			rm.timer.Stop()
		}
		return true
	case game.RoomPlaying:
		// The owner never came back: abort so players are not locked in.
		rm.hub.mu.Lock()
		ttl := rm.hub.cfg.OwnerAbandonTTL
		rm.hub.mu.Unlock()
		if gone, waiting := rm.state.OwnerGoneFor(now); waiting && gone >= ttl {
			_ = rm.mutateLocked(ctx, func(r *game.Room, now time.Time) error {
				return r.Abandon(now)
			}, "")
			rm.hub.log.Info("game aborted: owner did not return", "code", rm.code)
		}
	case game.RoomLobby:
		if hasClients || now.Sub(rm.lastActive) < rm.hub.cfg.LobbyIdleTTL {
			return false
		}
		_ = rm.mutateLocked(ctx, func(r *game.Room, now time.Time) error {
			r.Status = game.RoomClosed
			return nil
		}, "")
		rm.hub.log.Info("idle lobby closed", "code", rm.code)
	}
	return false
}

// ---------------------------------------------------------------- dedup

const dedupSize = 128

type dedupCache struct {
	order []string
	res   map[string]error
}

func (rm *Room) dedupFor(uid int64) *dedupCache {
	d := rm.dedup[uid]
	if d == nil {
		d = &dedupCache{res: map[string]error{}}
		rm.dedup[uid] = d
	}
	return d
}

func (d *dedupCache) get(id string) (error, bool) {
	err, ok := d.res[id]
	return err, ok
}

func (d *dedupCache) put(id string, err error) {
	if _, ok := d.res[id]; ok {
		return
	}
	d.order = append(d.order, id)
	d.res[id] = err
	if len(d.order) > dedupSize {
		delete(d.res, d.order[0])
		d.order = d.order[1:]
	}
}

// ExpirePhaseIn moves the running phase deadline to now+d. It exists for
// tests and manual debugging; it does not bypass any game rule.
func (rm *Room) ExpirePhaseIn(d time.Duration) {
	rm.mu.Lock()
	defer rm.mu.Unlock()
	g := rm.state.Game
	if g == nil || g.Status != game.GameActive || g.Paused || g.PhaseEndsAt.IsZero() {
		return
	}
	g.PhaseEndsAt = rm.hub.now().Add(d)
	rm.reschedule()
}

func reopenedFrom(prev, cur game.RoomStatus) bool {
	return prev == game.RoomFinished && cur == game.RoomLobby
}
