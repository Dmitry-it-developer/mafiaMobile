package hub

import (
	"encoding/json"
	"sync"

	"github.com/gomafia/server/internal/game"
)

// Envelope is every server -> client WebSocket message.
type Envelope struct {
	Type    string      `json:"type"`
	ID      string      `json:"id,omitempty"`
	OK      *bool       `json:"ok,omitempty"`
	Error   *game.Error `json:"error,omitempty"`
	Payload any         `json:"payload,omitempty"`
}

// Command is every client -> server WebSocket message.
type Command struct {
	ID      string          `json:"id"`
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

// Outgoing is a frame queued for a client. Close asks the writer to close
// the connection after sending the frame.
type Outgoing struct {
	Data  []byte
	Close bool
}

// Client is one WebSocket connection of a user to a room.
type Client struct {
	UserID int64
	out    chan Outgoing
	done   chan struct{}
	once   sync.Once
}

func NewClient(userID int64) *Client {
	return &Client{UserID: userID, out: make(chan Outgoing, 64), done: make(chan struct{})}
}

// Out yields frames to write to the socket.
func (c *Client) Out() <-chan Outgoing { return c.out }

// Done is closed when the client must be disconnected (slow consumer, kick).
func (c *Client) Done() <-chan struct{} { return c.done }

func (c *Client) Kill() { c.once.Do(func() { close(c.done) }) }

// Send queues a message without blocking. A client that cannot keep up is
// disconnected; it will resync on reconnect.
func (c *Client) Send(env Envelope) {
	c.send(env, false)
}

func (c *Client) send(env Envelope, closeAfter bool) {
	data, err := json.Marshal(env)
	if err != nil {
		return
	}
	select {
	case <-c.done:
	case c.out <- Outgoing{Data: data, Close: closeAfter}:
	default:
		c.Kill()
	}
}
