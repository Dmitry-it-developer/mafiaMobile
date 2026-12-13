// Package store persists users, room snapshots and game history.
package store

import (
	"context"
	"errors"
	"time"

	"github.com/gomafia/server/internal/game"
)

var (
	ErrNotFound        = errors.New("not found")
	ErrUsernameTaken   = errors.New("username taken")
	ErrCodeTaken       = errors.New("room code taken")
	ErrUserInOtherRoom = errors.New("user is a member of another active room")
	ErrNameConflict    = errors.New("name already used in the room")
	ErrNotGuest        = errors.New("account already has credentials")
)

type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"` // empty for guests
	IsGuest      bool      `json:"is_guest"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

// Store is implemented by the PostgreSQL store and the in-memory store.
type Store interface {
	CreateUser(ctx context.Context, username, passwordHash string) (User, error)
	// CreateGuest creates an anonymous account without credentials.
	CreateGuest(ctx context.Context) (User, error)
	// SetCredentials turns a guest into a regular account (same id and history).
	SetCredentials(ctx context.Context, id int64, username, passwordHash string) (User, error)
	UserByUsername(ctx context.Context, username string) (User, error)
	UserByID(ctx context.Context, id int64) (User, error)

	// CreateRoom inserts a new room and sets room.ID.
	CreateRoom(ctx context.Context, room *game.Room) error
	// SaveRoom atomically persists the room snapshot and its member list.
	// When the room has a game without an ID, a game row is created and
	// Game.ID is set. When the game has ended and history was not saved yet,
	// history rows are written and Game.HistorySaved is set.
	SaveRoom(ctx context.Context, room *game.Room) error
	// ActiveRooms loads rooms in lobby or playing status.
	ActiveRooms(ctx context.Context) ([]*game.Room, error)

	History(ctx context.Context, userID int64, limit, offset int) ([]game.HistoryRecord, int, error)
	HistoryEntry(ctx context.Context, userID, gameID int64) (game.HistoryRecord, error)
	// CompositionStats aggregates finished games with the given number of players.
	CompositionStats(ctx context.Context, players int) ([]game.CompositionStat, error)

	Ping(ctx context.Context) error
	Close()
}
