package game

import (
	"math/rand/v2"
	"strings"
	"time"
)

// NewRoom creates a lobby with the owner as the first member.
func NewRoom(code string, ownerID int64, ownerName string, mode OwnerMode, s Settings, now time.Time) (*Room, error) {
	name, err := NormalizeName(ownerName)
	if err != nil {
		return nil, err
	}
	if mode == "" {
		mode = ModePlayer
	}
	if mode != ModePlayer && mode != ModeHost {
		return nil, ErrInvalidMode
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return &Room{
		Code:      code,
		OwnerID:   ownerID,
		OwnerMode: mode,
		Status:    RoomLobby,
		Settings:  s,
		CreatedAt: now,
		Members: []*Member{{
			UserID:    ownerID,
			Name:      name,
			IsHost:    mode == ModeHost,
			Connected: false,
			JoinedAt:  now,
		}},
	}, nil
}

func (r *Room) Member(uid int64) *Member {
	for _, m := range r.Members {
		if m.UserID == uid {
			return m
		}
	}
	return nil
}

// Players returns members that take part in the game (excludes the host).
func (r *Room) Players() []*Member {
	out := make([]*Member, 0, len(r.Members))
	for _, m := range r.Members {
		if m.IsPlayer() {
			out = append(out, m)
		}
	}
	return out
}

func (r *Room) requireOwner(uid int64) error {
	if r.Member(uid) == nil {
		return ErrNotMember
	}
	if uid != r.OwnerID {
		return ErrNotOwner
	}
	return nil
}

func (r *Room) requireLobby() error {
	if r.Status != RoomLobby {
		return ErrNotInLobby
	}
	return nil
}

func (r *Room) nameTaken(name string, except int64) bool {
	for _, m := range r.Members {
		if m.UserID != except && strings.EqualFold(m.Name, name) {
			return true
		}
	}
	return false
}

// Join adds a player to the lobby. Joining a room the user is already in is
// a no-op (session restore must not create duplicates).
func (r *Room) Join(uid int64, rawName string, now time.Time) error {
	if m := r.Member(uid); m != nil {
		if r.IsActive() {
			return nil
		}
		return ErrRoomNotFound
	}
	switch r.Status {
	case RoomLobby:
	case RoomPlaying:
		return ErrGameStarted
	default:
		return ErrRoomNotFound
	}
	name, err := NormalizeName(rawName)
	if err != nil {
		return err
	}
	if r.nameTaken(name, 0) {
		return ErrNameTaken
	}
	if len(r.Players()) >= r.Settings.MaxPlayers {
		return ErrRoomFull
	}
	r.Members = append(r.Members, &Member{UserID: uid, Name: name, JoinedAt: now})
	return nil
}

func (r *Room) removeMember(uid int64) {
	for i, m := range r.Members {
		if m.UserID == uid {
			r.Members = append(r.Members[:i], r.Members[i+1:]...)
			return
		}
	}
}

// Leave removes the user from the lobby. If the owner leaves, the room closes.
func (r *Room) Leave(uid int64) error {
	if r.Member(uid) == nil {
		return ErrNotMember
	}
	if r.Status == RoomPlaying {
		if uid == r.OwnerID {
			return ErrOwnerCannotLeave
		}
		return newErr(CodeWrongPhase, "Покинуть комнату можно только до начала игры")
	}
	if err := r.requireLobby(); err != nil {
		return err
	}
	if uid == r.OwnerID {
		r.Status = RoomClosed
		return nil
	}
	r.removeMember(uid)
	return nil
}

// Kick removes another member from the lobby (owner only).
func (r *Room) Kick(actor, target int64) error {
	if err := r.requireOwner(actor); err != nil {
		return err
	}
	if err := r.requireLobby(); err != nil {
		return err
	}
	if target == actor {
		return ErrCannotKickSelf
	}
	if r.Member(target) == nil {
		return newErr(CodeInvalidTarget, "Игрок не найден в комнате")
	}
	r.removeMember(target)
	return nil
}

// Rename changes the member's display name in the lobby.
func (r *Room) Rename(uid int64, rawName string) error {
	m := r.Member(uid)
	if m == nil {
		return ErrNotMember
	}
	if err := r.requireLobby(); err != nil {
		return newErr(CodeWrongPhase, "Имя можно менять только до начала игры")
	}
	name, err := NormalizeName(rawName)
	if err != nil {
		return err
	}
	if r.nameTaken(name, uid) {
		return ErrNameTaken
	}
	m.Name = name
	return nil
}

// UpdateSettings applies a patch (owner, lobby only). Invalid patches leave
// the settings untouched.
func (r *Room) UpdateSettings(actor int64, p SettingsPatch) error {
	if err := r.requireOwner(actor); err != nil {
		return err
	}
	if err := r.requireLobby(); err != nil {
		return err
	}
	s := r.Settings
	s.Apply(p)
	if err := s.Validate(); err != nil {
		return err
	}
	mode := r.OwnerMode
	if p.OwnerMode != nil {
		mode = *p.OwnerMode
		if mode != ModePlayer && mode != ModeHost {
			return ErrInvalidMode
		}
	}
	players := len(r.Players())
	owner := r.Member(r.OwnerID)
	if mode != r.OwnerMode {
		if mode == ModePlayer {
			players++
		} else {
			players--
		}
	}
	if players > s.MaxPlayers {
		return errf(CodeInvalidSettings, "В комнате уже %d игроков — нельзя уменьшить лимит до %d", players, s.MaxPlayers).withField("max_players")
	}
	r.Settings = s
	r.OwnerMode = mode
	owner.IsHost = mode == ModeHost
	return nil
}

// Start assigns roles randomly and opens the role reveal phase.
func (r *Room) Start(actor int64, rng *rand.Rand, now time.Time) error {
	if err := r.requireOwner(actor); err != nil {
		return err
	}
	if err := r.requireLobby(); err != nil {
		return err
	}
	players := r.Players()
	n := len(players)
	if n < MinPlayers {
		return errf(CodeNotEnoughPlayers, "Для старта нужно минимум %d игроков, сейчас %d", MinPlayers, n).withField("players")
	}
	if n > r.Settings.MaxPlayers {
		return ErrRoomFull
	}
	if err := ValidateComposition(r.Settings.MafiaCount, r.Settings.DoctorCount, n); err != nil {
		return err
	}
	roles := make([]Role, 0, n)
	for i := 0; i < r.Settings.MafiaCount; i++ {
		roles = append(roles, RoleMafia)
	}
	for i := 0; i < r.Settings.DoctorCount; i++ {
		roles = append(roles, RoleDoctor)
	}
	for len(roles) < n {
		roles = append(roles, RoleCivilian)
	}
	rng.Shuffle(len(roles), func(i, j int) { roles[i], roles[j] = roles[j], roles[i] })
	for i, p := range players {
		p.Role = roles[i]
		p.Alive = true
		p.RoleConfirmed = false
		p.EliminatedRound = 0
		p.EliminatedCause = ""
	}
	if host := r.Member(r.OwnerID); host.IsHost {
		host.Role = RoleNone
		host.Alive = false
	}
	r.Status = RoomPlaying
	r.Game = &Game{
		Status:         GameActive,
		Phase:          PhaseRoleReveal,
		StartedAt:      now,
		PhaseStartedAt: now,
		Log:            []Announcement{},
	}
	// Owner disconnected at start, or someone already offline.
	r.autoPause(now)
	return nil
}

// Rematch returns a finished room to the lobby with the same company: same
// code, same names, settings kept. Members already sitting in another
// active room (busy) are dropped; online tells who is connected right now.
func (r *Room) Rematch(actor int64, online, busy map[int64]bool) error {
	if err := r.requireOwner(actor); err != nil {
		return err
	}
	if r.Status != RoomFinished || r.Game == nil {
		return newErr(CodeWrongPhase, "Реванш доступен только после окончания партии")
	}
	if busy[r.OwnerID] {
		return newErr(CodeAlreadyInRoom, "Вы уже состоите в другой комнате")
	}
	kept := r.Members[:0]
	for _, m := range r.Members {
		if busy[m.UserID] {
			continue
		}
		m.Role = RoleNone
		m.Alive = false
		m.RoleConfirmed = false
		m.EliminatedRound = 0
		m.EliminatedCause = ""
		m.Connected = online[m.UserID]
		kept = append(kept, m)
	}
	r.Members = kept
	r.Game = nil
	r.Status = RoomLobby
	return nil
}
