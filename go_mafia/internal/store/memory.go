package store

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gomafia/server/internal/game"
)

// Memory is an in-process store for development and tests. Data is lost on restart.
type Memory struct {
	mu         sync.Mutex
	users      map[int64]User
	byName     map[string]int64
	rooms      map[int64][]byte // snapshots
	roomStatus map[int64]game.RoomStatus
	activeCode map[string]int64
	userRoom   map[int64]int64
	history    map[int64][]game.HistoryRecord // by user
	finished   []game.CompositionStat         // one entry per finished game
	nextUser   int64
	nextRoom   int64
	nextGame   int64
}

func NewMemory() *Memory {
	return &Memory{
		users:      map[int64]User{},
		byName:     map[string]int64{},
		rooms:      map[int64][]byte{},
		roomStatus: map[int64]game.RoomStatus{},
		activeCode: map[string]int64{},
		userRoom:   map[int64]int64{},
		history:    map[int64][]game.HistoryRecord{},
	}
}

func (m *Memory) CreateUser(_ context.Context, username, hash string) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := strings.ToLower(username)
	if _, ok := m.byName[key]; ok {
		return User{}, ErrUsernameTaken
	}
	m.nextUser++
	u := User{ID: m.nextUser, Username: username, PasswordHash: hash, CreatedAt: time.Now().UTC()}
	m.users[u.ID] = u
	m.byName[key] = u.ID
	return u, nil
}

func (m *Memory) CreateGuest(context.Context) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextUser++
	u := User{ID: m.nextUser, IsGuest: true, CreatedAt: time.Now().UTC()}
	m.users[u.ID] = u
	return u, nil
}

func (m *Memory) SetCredentials(_ context.Context, id int64, username, hash string) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return User{}, ErrNotFound
	}
	if !u.IsGuest {
		return User{}, ErrNotGuest
	}
	key := strings.ToLower(username)
	if _, taken := m.byName[key]; taken {
		return User{}, ErrUsernameTaken
	}
	u.Username, u.PasswordHash, u.IsGuest = username, hash, false
	m.users[id] = u
	m.byName[key] = id
	return u, nil
}

func (m *Memory) UserByUsername(_ context.Context, username string) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id, ok := m.byName[strings.ToLower(username)]
	if !ok {
		return User{}, ErrNotFound
	}
	return m.users[id], nil
}

func (m *Memory) UserByID(_ context.Context, id int64) (User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

func (m *Memory) CreateRoom(_ context.Context, r *game.Room) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.activeCode[r.Code]; ok {
		return ErrCodeTaken
	}
	for _, mem := range r.Members {
		if _, ok := m.userRoom[mem.UserID]; ok {
			return ErrUserInOtherRoom
		}
	}
	m.nextRoom++
	r.ID = m.nextRoom
	return m.saveLocked(r)
}

func (m *Memory) SaveRoom(_ context.Context, r *game.Room) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.saveLocked(r)
}

func (m *Memory) saveLocked(r *game.Room) error {
	if r.IsActive() {
		for _, mem := range r.Members {
			if other, ok := m.userRoom[mem.UserID]; ok && other != r.ID {
				return ErrUserInOtherRoom
			}
		}
	}
	gameIDSet, historySet := false, false
	if r.Game != nil && r.Game.ID == 0 {
		m.nextGame++
		r.Game.ID = m.nextGame
		gameIDSet = true
	}
	if r.Game != nil && r.Game.Status != game.GameActive && !r.Game.HistorySaved {
		r.Game.HistorySaved = true
		historySet = true
	}
	data, err := json.Marshal(r)
	if err != nil {
		if gameIDSet {
			r.Game.ID = 0
		}
		if historySet {
			r.Game.HistorySaved = false
		}
		return err
	}
	if historySet {
		for _, h := range r.HistoryRecords() {
			m.history[h.UserID] = append(m.history[h.UserID], h)
		}
		if r.Game.Status == game.GameFinished {
			cs := game.CompositionStat{Players: len(r.Players()), Mafia: r.Settings.MafiaCount, Doctors: r.Settings.DoctorCount, Games: 1}
			if r.Game.Winner == game.SideMafia {
				cs.MafiaWins = 1
			}
			m.finished = append(m.finished, cs)
		}
	}
	m.rooms[r.ID] = data
	m.roomStatus[r.ID] = r.Status
	for uid, rid := range m.userRoom {
		if rid == r.ID {
			delete(m.userRoom, uid)
		}
	}
	if r.IsActive() {
		m.activeCode[r.Code] = r.ID
		for _, mem := range r.Members {
			m.userRoom[mem.UserID] = r.ID
		}
	} else if m.activeCode[r.Code] == r.ID {
		delete(m.activeCode, r.Code)
	}
	return nil
}

func (m *Memory) ActiveRooms(context.Context) ([]*game.Room, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []*game.Room
	for id, data := range m.rooms {
		s := m.roomStatus[id]
		if s != game.RoomLobby && s != game.RoomPlaying {
			continue
		}
		var r game.Room
		if err := json.Unmarshal(data, &r); err != nil {
			return nil, err
		}
		out = append(out, &r)
	}
	return out, nil
}

func (m *Memory) History(_ context.Context, uid int64, limit, offset int) ([]game.HistoryRecord, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	all := append([]game.HistoryRecord(nil), m.history[uid]...)
	sort.Slice(all, func(i, j int) bool { return all[i].EndedAt.After(all[j].EndedAt) })
	total := len(all)
	if offset >= total {
		return []game.HistoryRecord{}, total, nil
	}
	end := offset + limit
	if end > total {
		end = total
	}
	return all[offset:end], total, nil
}

func (m *Memory) HistoryEntry(_ context.Context, uid, gameID int64) (game.HistoryRecord, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, h := range m.history[uid] {
		if h.GameID == gameID {
			return h, nil
		}
	}
	return game.HistoryRecord{}, ErrNotFound
}

func (m *Memory) CompositionStats(_ context.Context, players int) ([]game.CompositionStat, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	agg := map[[2]int]*game.CompositionStat{}
	var out []game.CompositionStat
	for _, f := range m.finished {
		if f.Players != players {
			continue
		}
		k := [2]int{f.Mafia, f.Doctors}
		if agg[k] == nil {
			agg[k] = &game.CompositionStat{Players: players, Mafia: f.Mafia, Doctors: f.Doctors}
		}
		agg[k].Games++
		agg[k].MafiaWins += f.MafiaWins
	}
	for _, s := range agg {
		out = append(out, *s)
	}
	return out, nil
}

func (m *Memory) Ping(context.Context) error { return nil }
func (m *Memory) Close()                     {}
