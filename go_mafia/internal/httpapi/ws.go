package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/websocket"

	"github.com/gomafia/server/internal/game"
	"github.com/gomafia/server/internal/hub"
)

const (
	wsWriteWait  = 10 * time.Second
	wsPongWait   = 60 * time.Second
	wsPingPeriod = 25 * time.Second
	wsMaxMessage = 8 << 10
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 8192,
	// Native mobile clients do not send a browser Origin; auth is the JWT.
	CheckOrigin: func(*http.Request) bool { return true },
}

func jsonRaw(v any) (json.RawMessage, error) {
	b, err := json.Marshal(v)
	return json.RawMessage(b), err
}

func okPtr(b bool) *bool { return &b }

// websocket upgrades GET /api/v1/ws?room=CODE. The token is taken from the
// Authorization header or the "token" query parameter.
func (s *Server) websocket(w http.ResponseWriter, r *http.Request) {
	tok := bearer(r)
	if tok == "" {
		tok = r.URL.Query().Get("token")
	}
	uid, err := s.tokens.Parse(tok)
	if err != nil {
		writeError(w, &game.Error{Code: game.CodeUnauthorized, Message: "Требуется вход в аккаунт"})
		return
	}
	code := r.URL.Query().Get("room")
	var rm *hub.Room
	if code == "" {
		rm = s.hub.ActiveRoom(uid)
		if rm == nil {
			writeError(w, game.ErrRoomNotFound)
			return
		}
	} else if rm, err = s.hub.Get(code); err != nil {
		writeError(w, err)
		return
	}
	if !rm.IsMember(uid) {
		writeError(w, game.ErrNotMember)
		return
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return // upgrader already wrote the error
	}
	c := hub.NewClient(uid)
	go s.wsWriter(conn, c)
	if err := rm.Attach(c); err != nil {
		var ge *game.Error
		ge, _ = err.(*game.Error)
		c.Send(hub.Envelope{Type: "error", Error: ge})
		time.Sleep(100 * time.Millisecond)
		c.Kill()
		return
	}
	s.wsReader(conn, c, rm)
	rm.Detach(c)
	c.Kill()
}

func (s *Server) wsReader(conn *websocket.Conn, c *hub.Client, rm *hub.Room) {
	conn.SetReadLimit(wsMaxMessage)
	_ = conn.SetReadDeadline(time.Now().Add(wsPongWait))
	conn.SetPongHandler(func(string) error { return conn.SetReadDeadline(time.Now().Add(wsPongWait)) })
	bucket := tokenBucket{tokens: wsCmdBurst}
	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return
		}
		_ = conn.SetReadDeadline(time.Now().Add(wsPongWait))
		select {
		case <-c.Done():
			return
		default:
		}
		var cmd hub.Command
		if err := json.Unmarshal(data, &cmd); err != nil || cmd.Type == "" {
			c.Send(hub.Envelope{Type: "ack", ID: cmd.ID, OK: okPtr(false),
				Error: &game.Error{Code: game.CodeBadRequest, Message: "Некорректное сообщение"}})
			continue
		}
		switch cmd.Type {
		case "ping":
			c.Send(hub.Envelope{Type: "pong", ID: cmd.ID})
			continue
		case "sync":
			rm.SendState(c)
			c.Send(hub.Envelope{Type: "ack", ID: cmd.ID, OK: okPtr(true)})
			continue
		case "join":
			c.Send(hub.Envelope{Type: "ack", ID: cmd.ID, OK: okPtr(false),
				Error: &game.Error{Code: game.CodeUnknownCommand, Message: "Вход в комнату выполняется через HTTP"}})
			continue
		}
		if !bucket.take(time.Now()) {
			c.Send(hub.Envelope{Type: "ack", ID: cmd.ID, OK: okPtr(false),
				Error: &game.Error{Code: "rate_limited", Message: "Слишком много действий, подождите секунду"}})
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		err = rm.Exec(ctx, c.UserID, cmd)
		cancel()
		if err != nil {
			ge, ok := err.(*game.Error)
			if !ok {
				ge = &game.Error{Code: game.CodeInternal, Message: "Внутренняя ошибка сервера"}
			}
			c.Send(hub.Envelope{Type: "ack", ID: cmd.ID, OK: okPtr(false), Error: ge})
			// Make sure the client shows the authoritative state after a rejection.
			rm.SendState(c)
			continue
		}
		c.Send(hub.Envelope{Type: "ack", ID: cmd.ID, OK: okPtr(true)})
	}
}

func (s *Server) wsWriter(conn *websocket.Conn, c *hub.Client) {
	ping := time.NewTicker(wsPingPeriod)
	defer func() {
		ping.Stop()
		_ = conn.Close()
	}()
	for {
		select {
		case <-c.Done():
			// Flush what is queued, then close.
			for {
				select {
				case msg := <-c.Out():
					_ = conn.SetWriteDeadline(time.Now().Add(wsWriteWait))
					_ = conn.WriteMessage(websocket.TextMessage, msg.Data)
				default:
					_ = conn.WriteControl(websocket.CloseMessage,
						websocket.FormatCloseMessage(websocket.CloseNormalClosure, ""), time.Now().Add(time.Second))
					return
				}
			}
		case msg := <-c.Out():
			_ = conn.SetWriteDeadline(time.Now().Add(wsWriteWait))
			if err := conn.WriteMessage(websocket.TextMessage, msg.Data); err != nil {
				c.Kill()
				return
			}
			if msg.Close {
				_ = conn.WriteControl(websocket.CloseMessage,
					websocket.FormatCloseMessage(websocket.CloseNormalClosure, "removed"), time.Now().Add(time.Second))
				c.Kill()
				return
			}
		case <-ping.C:
			if err := conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(wsWriteWait)); err != nil {
				c.Kill()
				return
			}
		}
	}
}

// A phone taps a few times a second at most; a client flooding the room with
// commands would hold the room lock and the database for everybody else.
const (
	wsCmdPerSecond = 10
	wsCmdBurst     = 20
)

type tokenBucket struct {
	tokens float64
	last   time.Time
}

func (b *tokenBucket) take(now time.Time) bool {
	if !b.last.IsZero() {
		b.tokens += now.Sub(b.last).Seconds() * wsCmdPerSecond
		if b.tokens > wsCmdBurst {
			b.tokens = wsCmdBurst
		}
	}
	b.last = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}
