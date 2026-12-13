// Package bot is a scripted player that talks to the server exactly like a
// mobile client: guest login, REST to enter a room, WebSocket to play.
// It is a development and QA tool: fill a room with bots and test the app
// from a single phone, or run full games against a deployed server.
package bot

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	mrand "math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"github.com/gomafia/server/internal/game"
)

type Config struct {
	Server   string        // base URL, e.g. http://localhost:8080
	Name     string        // display name in the room
	MinDelay time.Duration // "thinking" time before an action
	MaxDelay time.Duration

	// Owner-only behaviour.
	StartWhen  int  // start the game once this many players are in (0 = never)
	FastDay    bool // end the discussion right away
	AutoResume bool // continue without disconnected players
	Games      int  // games to play in a row; the owner starts rematches (0 = 1)
	Suspect    bool // point a finger during the day, like real players do

	Logf func(format string, args ...any) // optional
	// OnAck reports how long the server took to accept or reject a command.
	OnAck func(cmd string, latency time.Duration, errCode string)
	// OnState is called for every state frame the bot receives.
	OnState func(v game.View)
}

type Bot struct {
	cfg   Config
	http  *http.Client
	token string
	ID    int64
	rng   *mrand.Rand

	wmu  sync.Mutex
	conn *websocket.Conn

	smu  sync.Mutex
	sent map[string]sentCmd
}

type sentCmd struct {
	typ string
	at  time.Time
}

func New(cfg Config) *Bot {
	if cfg.MaxDelay < cfg.MinDelay {
		cfg.MaxDelay = cfg.MinDelay
	}
	if cfg.Logf == nil {
		cfg.Logf = func(string, ...any) {}
	}
	if cfg.Games < 1 {
		cfg.Games = 1
	}
	cfg.Server = strings.TrimRight(cfg.Server, "/")
	var seed [16]byte
	_, _ = rand.Read(seed[:])
	return &Bot{
		cfg:  cfg,
		http: &http.Client{Timeout: 10 * time.Second},
		rng:  mrand.New(mrand.NewPCG(uint64(seed[0])<<56|uint64(seed[1])<<48|uint64(seed[2])<<40|uint64(seed[3]), uint64(seed[8]))),
	}
}

// APIError is an error returned by the server.
type APIError struct {
	Status int
	Err    game.Error
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%d %s: %s", e.Status, e.Err.Code, e.Err.Message)
}

func (b *Bot) do(ctx context.Context, method, path string, body, out any) error {
	var rd io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		rd = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, b.cfg.Server+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if b.token != "" {
		req.Header.Set("Authorization", "Bearer "+b.token)
	}
	resp, err := b.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		var e struct {
			Error game.Error `json:"error"`
		}
		_ = json.Unmarshal(data, &e)
		return &APIError{Status: resp.StatusCode, Err: e.Error}
	}
	if out != nil && len(data) > 0 {
		return json.Unmarshal(data, out)
	}
	return nil
}

// Guest creates an anonymous account for the bot.
func (b *Bot) Guest(ctx context.Context) error {
	var resp struct {
		Token string `json:"token"`
		User  struct {
			ID int64 `json:"id"`
		} `json:"user"`
	}
	if err := b.do(ctx, "POST", "/api/v1/auth/guest", nil, &resp); err != nil {
		return err
	}
	b.token, b.ID = resp.Token, resp.User.ID
	return nil
}

// CreateRoom creates a room owned by the bot and returns its code.
func (b *Bot) CreateRoom(ctx context.Context, req map[string]any) (game.View, error) {
	req["name"] = b.cfg.Name
	var v game.View
	err := b.do(ctx, "POST", "/api/v1/rooms", req, &v)
	return v, err
}

// Join enters a room by code.
func (b *Bot) Join(ctx context.Context, code string) error {
	return b.do(ctx, "POST", "/api/v1/rooms/"+url.PathEscape(code)+"/join", map[string]string{"name": b.cfg.Name}, nil)
}

func newID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func (b *Bot) send(typ string, payload any) error {
	id := newID()
	msg := map[string]any{"id": id, "type": typ}
	if payload != nil {
		msg["payload"] = payload
	}
	if b.cfg.OnAck != nil {
		b.smu.Lock()
		if b.sent == nil {
			b.sent = map[string]sentCmd{}
		}
		b.sent[id] = sentCmd{typ: typ, at: time.Now()}
		b.smu.Unlock()
	}
	b.wmu.Lock()
	defer b.wmu.Unlock()
	_ = b.conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
	return b.conn.WriteJSON(msg)
}

type incoming struct {
	Type    string          `json:"type"`
	ID      string          `json:"id"`
	OK      *bool           `json:"ok"`
	Error   *game.Error     `json:"error"`
	Payload json.RawMessage `json:"payload"`
}

// ErrRemoved is returned when the bot was kicked or the room was closed.
var ErrRemoved = errors.New("removed from the room")

// Play connects to the room and plays until the game ends. It returns the
// final state the bot saw.
func (b *Bot) Play(ctx context.Context, code string) (game.View, error) {
	wsURL := "ws" + strings.TrimPrefix(b.cfg.Server, "http") + "/api/v1/ws?room=" + url.QueryEscape(code)
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, wsURL, http.Header{"Authorization": {"Bearer " + b.token}})
	if err != nil {
		return game.View{}, err
	}
	b.conn = conn
	defer conn.Close()

	states := make(chan game.View, 16)
	readErr := make(chan error, 1)
	go func() {
		for {
			_, data, err := conn.ReadMessage()
			if err != nil {
				readErr <- err
				return
			}
			var m incoming
			if json.Unmarshal(data, &m) != nil {
				continue
			}
			switch m.Type {
			case "state":
				var v game.View
				if json.Unmarshal(m.Payload, &v) == nil {
					select {
					case states <- v:
					default: // drop: a newer state will follow
						<-states
						states <- v
					}
				}
			case "kicked", "left", "room_closed":
				readErr <- ErrRemoved
				return
			case "ack":
				code := ""
				if m.OK != nil && !*m.OK && m.Error != nil {
					code = m.Error.Code
					b.cfg.Logf("%s: команда отклонена: %s", b.cfg.Name, m.Error.Message)
				}
				if b.cfg.OnAck != nil {
					b.smu.Lock()
					s, ok := b.sent[m.ID]
					delete(b.sent, m.ID)
					b.smu.Unlock()
					if ok {
						b.cfg.OnAck(s.typ, time.Since(s.at), code)
					}
				}
			}
		}
	}()

	var last game.View
	var timer *time.Timer
	var timerC <-chan time.Time
	var pending func()
	planned := ""
	logged := 0
	finished := map[int64]bool{}

	for {
		select {
		case <-ctx.Done():
			return last, ctx.Err()
		case err := <-readErr:
			return last, err
		case v := <-states:
			last = v
			if b.cfg.OnState != nil {
				b.cfg.OnState(v)
			}
			if v.Game != nil {
				if logged > len(v.Game.Log) {
					logged = 0 // a rematch started a new game
				}
				for ; logged < len(v.Game.Log); logged++ {
					b.cfg.Logf("[%s] %s", v.Room.Code, v.Game.Log[logged].Text)
				}
				if v.Game.Status != game.GameActive {
					finished[v.Game.ID] = true
					if len(finished) >= b.cfg.Games {
						return v, nil
					}
				}
			}
			key, fn := b.decide(v)
			if key != planned {
				planned = key
				if timer != nil {
					timer.Stop()
					timerC = nil
				}
				if fn != nil {
					pending = fn
					timer = time.NewTimer(b.delay())
					timerC = timer.C
				}
			}
		case <-timerC:
			timerC = nil
			if pending != nil {
				pending()
				pending = nil
			}
		}
	}
}

func (b *Bot) delay() time.Duration {
	span := b.cfg.MaxDelay - b.cfg.MinDelay
	if span <= 0 {
		return b.cfg.MinDelay
	}
	return b.cfg.MinDelay + time.Duration(b.rng.Int64N(int64(span)))
}

// decide returns a key describing the planned action (to avoid repeating it)
// and the action itself.
func (b *Bot) decide(v game.View) (string, func()) {
	me := v.Me
	if v.Room.Status == game.RoomLobby {
		if me.IsOwner && b.cfg.StartWhen > 0 && v.Room.CanStart && v.Room.PlayerCnt >= b.cfg.StartWhen && allConnected(v) {
			return fmt.Sprintf("start-%d", v.Room.Version), func() { _ = b.send("start_game", nil) }
		}
		return "lobby", nil
	}
	g := v.Game
	if g == nil {
		return "", nil
	}
	if g.Status != game.GameActive {
		if me.IsOwner && v.Room.CanRematch {
			// Version in the key: a rejected rematch is retried on the next state.
			return fmt.Sprintf("rematch-%d-%d", g.ID, v.Room.Version), func() { _ = b.send("rematch", nil) }
		}
		return fmt.Sprintf("over-%d", g.ID), nil
	}
	phaseKey := fmt.Sprintf("%s-%d-%d", g.Phase, g.Round, len(g.Log))
	if g.Paused {
		if me.IsOwner && b.cfg.AutoResume && g.PauseReason == game.PausePlayerDisconnected {
			return "resume-" + phaseKey, func() { _ = b.send("resume", nil) }
		}
		return "paused-" + phaseKey, nil
	}
	if me.IsOwner && b.cfg.FastDay && g.Phase == game.PhaseDay {
		return "skip-" + phaseKey, func() { _ = b.send("end_phase", nil) }
	}
	a := me.Action
	if b.cfg.Suspect && me.Alive && g.Phase == game.PhaseDay && (a == nil || a.Done) {
		var others []int64
		for _, p := range v.Players {
			if p.Alive && p.UserID != me.UserID {
				others = append(others, p.UserID)
			}
		}
		if len(others) > 0 {
			target := others[b.rng.IntN(len(others))]
			return "suspect-" + phaseKey, func() { _ = b.send("suspect", map[string]any{"target_id": target}) }
		}
	}
	if a == nil || a.Done {
		return "idle-" + phaseKey, nil
	}
	switch a.Type {
	case "confirm_role":
		return "confirm", func() { _ = b.send("confirm_role", nil) }
	case "night_kill", "heal", "vote":
		target, ok := b.pickTarget(v, a)
		if !ok {
			return "none-" + phaseKey, nil
		}
		cmd := "vote"
		if a.Type != "vote" {
			cmd = "night_action"
		}
		// The key must not depend on the random target, otherwise every new
		// state would re-plan the action and the bot might never act.
		return a.Type + "-" + phaseKey, func() {
			_ = b.send(cmd, map[string]any{"target_id": target})
		}
	}
	return "", nil
}

// pickTarget: mafia follows the allies' choice so kills actually happen and
// never votes against allies; everyone else picks at random.
func (b *Bot) pickTarget(v game.View, a *game.Action) (int64, bool) {
	targets := a.Targets
	if len(targets) == 0 {
		return 0, false
	}
	if v.Me.Role == game.RoleMafia {
		if a.Type == "night_kill" && v.Game != nil {
			for ally, t := range v.Game.MafiaTargets {
				if ally != v.Me.UserID && containsID(targets, t) {
					return t, true
				}
			}
		}
		allies := map[int64]bool{}
		for _, p := range v.Players {
			if p.Role == game.RoleMafia {
				allies[p.UserID] = true
			}
		}
		var safe []int64
		for _, t := range targets {
			if !allies[t] {
				safe = append(safe, t)
			}
		}
		if len(safe) > 0 {
			targets = safe
		}
		if a.Type == "night_kill" && v.Game != nil {
			// All mafia bots see the same target list, so the same index
			// gives them the same victim without talking to each other.
			return targets[(v.Game.Round*7+int(v.Game.ID))%len(targets)], true
		}
	}
	return targets[b.rng.IntN(len(targets))], true
}

func allConnected(v game.View) bool {
	for _, p := range v.Players {
		if !p.Connected {
			return false
		}
	}
	return true
}

func containsID(ids []int64, id int64) bool {
	for _, x := range ids {
		if x == id {
			return true
		}
	}
	return false
}
