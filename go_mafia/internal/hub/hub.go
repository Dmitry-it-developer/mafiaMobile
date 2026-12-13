// Package hub owns live rooms: it serializes commands per room, persists
// every change, runs phase timers and pushes personalized state to clients.
package hub

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	mrand "math/rand/v2"
	"strings"
	"sync"
	"time"

	"github.com/gomafia/server/internal/game"
	"github.com/gomafia/server/internal/store"
)

type Config struct {
	// DisconnectGrace is how long a user may have no sockets before being
	// marked as disconnected (smooths over quick reconnects).
	DisconnectGrace time.Duration
	// FinishedTTL is how long a finished/closed room stays in memory after
	// its last client leaves.
	FinishedTTL time.Duration
	// LobbyIdleTTL closes lobbies nobody is connected to for this long.
	LobbyIdleTTL time.Duration
	// InviteURL is the invite link template; {code} is replaced by the room code.
	InviteURL string
	// OwnerAbandonTTL aborts a running game whose owner has been offline
	// this long, so the players are not stuck in it forever.
	OwnerAbandonTTL time.Duration
}

func DefaultConfig() Config {
	return Config{DisconnectGrace: 5 * time.Second, FinishedTTL: 15 * time.Minute, LobbyIdleTTL: 6 * time.Hour,
		InviteURL: "mafia://join/{code}", OwnerAbandonTTL: 10 * time.Minute}
}

// SetOwnerAbandonTTL changes the abandon timeout (tests).
func (h *Hub) SetOwnerAbandonTTL(d time.Duration) {
	h.mu.Lock()
	h.cfg.OwnerAbandonTTL = d
	h.mu.Unlock()
}

// Sweep runs one cleanup pass immediately (also used by tests).
func (h *Hub) Sweep(ctx context.Context) { h.cleanup(ctx) }

func (h *Hub) inviteURL(code string) string {
	if h.cfg.InviteURL == "" {
		return ""
	}
	return strings.ReplaceAll(h.cfg.InviteURL, "{code}", code)
}

// busyElsewhere reports which of the users sit in another active room.
func (h *Hub) busyElsewhere(rm *Room, uids []int64) map[int64]bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	busy := map[int64]bool{}
	for _, uid := range uids {
		if other, ok := h.userRoom[uid]; ok && other != rm {
			busy[uid] = true
		}
	}
	return busy
}

type Hub struct {
	store store.Store
	cfg   Config
	log   *slog.Logger

	mu       sync.Mutex
	rooms    map[string]*Room // by code, includes recently finished rooms
	userRoom map[int64]*Room  // active (lobby/playing) membership

	rngMu sync.Mutex
	rng   *mrand.Rand

	now func() time.Time
}

func New(st store.Store, cfg Config, log *slog.Logger) *Hub {
	var seed [32]byte
	_, _ = rand.Read(seed[:])
	return &Hub{
		store:    st,
		cfg:      cfg,
		log:      log,
		rooms:    map[string]*Room{},
		userRoom: map[int64]*Room{},
		rng:      mrand.New(mrand.NewChaCha8(seed)),
		now:      func() time.Time { return time.Now().UTC().Truncate(time.Millisecond) },
	}
}

const codeAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func (h *Hub) newCode() string {
	h.rngMu.Lock()
	defer h.rngMu.Unlock()
	b := make([]byte, 6)
	for i := range b {
		b[i] = codeAlphabet[h.rng.IntN(len(codeAlphabet))]
	}
	return string(b)
}

func NormalizeCode(code string) string { return strings.ToUpper(strings.TrimSpace(code)) }

// Restore loads active rooms after a restart. Everyone is offline until they
// reconnect, so running games are paused until the owner returns.
func (h *Hub) Restore(ctx context.Context) error {
	rooms, err := h.store.ActiveRooms(ctx)
	if err != nil {
		return err
	}
	now := h.now()
	for _, st := range rooms {
		for _, m := range st.Members {
			st.SetConnected(m.UserID, false, now)
		}
		rm := newRoom(h, st)
		if err := h.store.SaveRoom(ctx, st); err != nil {
			return fmt.Errorf("restore room %s: %w", st.Code, err)
		}
		h.mu.Lock()
		h.rooms[st.Code] = rm
		for _, m := range st.Members {
			h.userRoom[m.UserID] = rm
		}
		h.mu.Unlock()
		rm.mu.Lock()
		rm.reschedule()
		rm.mu.Unlock()
	}
	h.log.Info("rooms restored", "count", len(rooms))
	return nil
}

func alreadyInRoom(code string) *game.Error {
	return &game.Error{Code: game.CodeAlreadyInRoom, Message: "Вы уже состоите в комнате " + code + ". Сначала покиньте её"}
}

// CreateRoom creates a lobby owned by uid.
func (h *Hub) CreateRoom(ctx context.Context, uid int64, name string, mode game.OwnerMode, s game.Settings) (*Room, game.View, error) {
	if cur := h.ActiveRoom(uid); cur != nil {
		return nil, game.View{}, alreadyInRoom(cur.Code())
	}
	now := h.now()
	for attempt := 0; attempt < 10; attempt++ {
		code := h.newCode()
		h.mu.Lock()
		_, busy := h.rooms[code]
		h.mu.Unlock()
		if busy {
			continue
		}
		st, err := game.NewRoom(code, uid, name, mode, s, now)
		if err != nil {
			return nil, game.View{}, err
		}
		st.Version = 1
		if err := h.store.CreateRoom(ctx, st); err != nil {
			if errors.Is(err, store.ErrCodeTaken) {
				continue
			}
			if errors.Is(err, store.ErrUserInOtherRoom) {
				return nil, game.View{}, alreadyInRoom("")
			}
			return nil, game.View{}, err
		}
		rm := newRoom(h, st)
		h.mu.Lock()
		h.rooms[code] = rm
		h.userRoom[uid] = rm
		h.mu.Unlock()
		v, _ := rm.View(uid)
		h.log.Info("room created", "code", code, "owner", uid, "mode", st.OwnerMode)
		return rm, v, nil
	}
	return nil, game.View{}, errors.New("could not allocate a room code")
}

// Get returns a room by code (active or recently finished).
func (h *Hub) Get(code string) (*Room, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	rm, ok := h.rooms[NormalizeCode(code)]
	if !ok {
		return nil, game.ErrRoomNotFound
	}
	return rm, nil
}

// ActiveRoom returns the lobby/playing room the user is in, if any.
func (h *Hub) ActiveRoom(uid int64) *Room {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.userRoom[uid]
}

// Join adds uid to the room with the given code.
func (h *Hub) Join(ctx context.Context, uid int64, code, name string) (*Room, game.View, error) {
	rm, err := h.Get(code)
	if err != nil {
		return nil, game.View{}, err
	}
	if cur := h.ActiveRoom(uid); cur != nil && cur != rm {
		return nil, game.View{}, alreadyInRoom(cur.Code())
	}
	payload, _ := json.Marshal(map[string]string{"name": name})
	if err := rm.Exec(ctx, uid, Command{Type: "join", Payload: payload}); err != nil {
		return nil, game.View{}, err
	}
	v, err := rm.View(uid)
	return rm, v, err
}

func (h *Hub) setMembership(uid int64, rm *Room, active bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if active {
		h.userRoom[uid] = rm
	} else if h.userRoom[uid] == rm {
		delete(h.userRoom, uid)
	}
}

// Run performs periodic cleanup until ctx is cancelled.
func (h *Hub) Run(ctx context.Context) {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			h.cleanup(ctx)
		}
	}
}

func (h *Hub) cleanup(ctx context.Context) {
	h.mu.Lock()
	all := make([]*Room, 0, len(h.rooms))
	for _, rm := range h.rooms {
		all = append(all, rm)
	}
	h.mu.Unlock()

	now := h.now()
	for _, rm := range all {
		drop := rm.collectable(ctx, now)
		if drop {
			h.mu.Lock()
			if h.rooms[rm.code] == rm {
				delete(h.rooms, rm.code)
			}
			h.mu.Unlock()
		}
	}
}

// Shutdown stops timers. State is already persisted after every change.
func (h *Hub) Shutdown() {
	h.mu.Lock()
	all := make([]*Room, 0, len(h.rooms))
	for _, rm := range h.rooms {
		all = append(all, rm)
	}
	h.mu.Unlock()
	for _, rm := range all {
		rm.mu.Lock()
		if rm.timer != nil {
			rm.timer.Stop()
		}
		for _, t := range rm.discTimers {
			t.Stop()
		}
		rm.closed = true
		rm.mu.Unlock()
	}
}
