package game

import (
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MinPlayers    = 5
	MaxPlayers    = 12
	MinTimerSec   = 15
	MaxTimerSec   = 600
	NameMinLength = 2
	NameMaxLength = 20
)

type Role string

const (
	RoleNone     Role = ""
	RoleMafia    Role = "mafia"
	RoleDoctor   Role = "doctor"
	RoleCivilian Role = "civilian"
)

// Side is a team. Doctors and civilians are on the town side.
type Side string

const (
	SideNone  Side = ""
	SideMafia Side = "mafia"
	SideTown  Side = "town"
)

func (r Role) Side() Side {
	switch r {
	case RoleMafia:
		return SideMafia
	case RoleDoctor, RoleCivilian:
		return SideTown
	}
	return SideNone
}

type OwnerMode string

const (
	ModePlayer OwnerMode = "player" // owner plays and gets a role
	ModeHost   OwnerMode = "host"   // owner moderates: sees everything, no role
)

type RoomStatus string

const (
	RoomLobby    RoomStatus = "lobby"
	RoomPlaying  RoomStatus = "playing"
	RoomFinished RoomStatus = "finished" // game over or aborted
	RoomClosed   RoomStatus = "closed"   // owner left the lobby
)

type Phase string

const (
	PhaseRoleReveal Phase = "role_reveal"
	PhaseNight      Phase = "night"
	PhaseDay        Phase = "day" // discussion
	PhaseVote       Phase = "vote"
	PhaseRevote     Phase = "revote"
	PhaseFinished   Phase = "finished"
	PhaseAborted    Phase = "aborted"
)

type GameStatus string

const (
	GameActive   GameStatus = "active"
	GameFinished GameStatus = "finished"
	GameAborted  GameStatus = "aborted"
)

type PauseReason string

const (
	PauseNone               PauseReason = ""
	PauseManual             PauseReason = "manual"
	PauseOwnerDisconnected  PauseReason = "owner_disconnected"
	PausePlayerDisconnected PauseReason = "player_disconnected"
)

// Settings are configured by the owner in the lobby.
type Settings struct {
	MaxPlayers        int  `json:"max_players"`
	MafiaCount        int  `json:"mafia_count"`
	DoctorCount       int  `json:"doctor_count"`
	NightSeconds      int  `json:"night_seconds"`
	DiscussionSeconds int  `json:"discussion_seconds"`
	VoteSeconds       int  `json:"vote_seconds"`
	RevoteSeconds     int  `json:"revote_seconds"`
	RevealRoleOnDeath bool `json:"reveal_role_on_death"` // true: reveal immediately; false: only after the game
}

// SettingsPatch carries optional changes; nil fields are left untouched.
type SettingsPatch struct {
	MaxPlayers        *int       `json:"max_players,omitempty"`
	MafiaCount        *int       `json:"mafia_count,omitempty"`
	DoctorCount       *int       `json:"doctor_count,omitempty"`
	NightSeconds      *int       `json:"night_seconds,omitempty"`
	DiscussionSeconds *int       `json:"discussion_seconds,omitempty"`
	VoteSeconds       *int       `json:"vote_seconds,omitempty"`
	RevoteSeconds     *int       `json:"revote_seconds,omitempty"`
	RevealRoleOnDeath *bool      `json:"reveal_role_on_death,omitempty"`
	OwnerMode         *OwnerMode `json:"owner_mode,omitempty"`
}

// DefaultSettings returns defaults for a room of maxPlayers seats.
func DefaultSettings(maxPlayers int) Settings {
	if maxPlayers == 0 {
		maxPlayers = 10
	}
	mafia := heuristicMafia(maxPlayers)
	return Settings{
		MaxPlayers:        maxPlayers,
		MafiaCount:        mafia,
		DoctorCount:       1,
		NightSeconds:      60,
		DiscussionSeconds: 180,
		VoteSeconds:       60,
		RevoteSeconds:     30,
		RevealRoleOnDeath: false,
	}
}

func (s *Settings) Apply(p SettingsPatch) {
	set := func(dst *int, v *int) {
		if v != nil {
			*dst = *v
		}
	}
	set(&s.MaxPlayers, p.MaxPlayers)
	set(&s.MafiaCount, p.MafiaCount)
	set(&s.DoctorCount, p.DoctorCount)
	set(&s.NightSeconds, p.NightSeconds)
	set(&s.DiscussionSeconds, p.DiscussionSeconds)
	set(&s.VoteSeconds, p.VoteSeconds)
	set(&s.RevoteSeconds, p.RevoteSeconds)
	if p.RevealRoleOnDeath != nil {
		s.RevealRoleOnDeath = *p.RevealRoleOnDeath
	}
}

// Validate checks absolute bounds. The exact role composition is checked
// against the real number of players on start (ValidateComposition).
func (s Settings) Validate() *Error {
	if s.MaxPlayers < MinPlayers || s.MaxPlayers > MaxPlayers {
		return errf(CodeInvalidSettings, "Количество игроков должно быть от %d до %d", MinPlayers, MaxPlayers).withField("max_players")
	}
	timers := []struct {
		v           int
		name, field string
	}{
		{s.NightSeconds, "ночи", "night_seconds"},
		{s.DiscussionSeconds, "обсуждения", "discussion_seconds"},
		{s.VoteSeconds, "голосования", "vote_seconds"},
		{s.RevoteSeconds, "повторного голосования", "revote_seconds"},
	}
	for _, t := range timers {
		if t.v < MinTimerSec || t.v > MaxTimerSec {
			return errf(CodeInvalidSettings, "Длительность %s должна быть от %d до %d секунд", t.name, MinTimerSec, MaxTimerSec).withField(t.field)
		}
	}
	return ValidateComposition(s.MafiaCount, s.DoctorCount, s.MaxPlayers)
}

// ValidateComposition checks roles against n active players:
// >=1 mafia, >=1 doctor, >=1 civilian and mafia < everyone else.
func ValidateComposition(mafia, doctors, n int) *Error {
	if mafia < 1 {
		return newErr(CodeInvalidRoles, "Нужна хотя бы одна мафия").withField("mafia_count")
	}
	if doctors < 1 {
		return newErr(CodeInvalidRoles, "Нужен хотя бы один доктор").withField("doctor_count")
	}
	if mafia >= n-mafia {
		return errf(CodeInvalidRoles, "Мафий (%d) должно быть меньше, чем остальных игроков (%d)", mafia, n-mafia).withField("mafia_count")
	}
	if mafia+doctors >= n {
		return errf(CodeInvalidRoles, "Для %d игроков слишком много особых ролей: должен остаться хотя бы один мирный житель", n).withField("doctor_count")
	}
	return nil
}

// NormalizeName trims spaces and checks the 2..20 length rule.
func NormalizeName(name string) (string, *Error) {
	name = strings.TrimSpace(name)
	n := utf8.RuneCountInString(name)
	if n < NameMinLength || n > NameMaxLength {
		return "", errf(CodeNameInvalid, "Имя должно быть от %d до %d символов", NameMinLength, NameMaxLength).withField("name")
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return "", newErr(CodeNameInvalid, "Имя содержит недопустимые символы").withField("name")
		}
	}
	return name, nil
}

// Member is a participant of a room: a player or the host (owner in host mode).
type Member struct {
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	IsHost    bool      `json:"is_host"`
	Connected bool      `json:"connected"`
	JoinedAt  time.Time `json:"joined_at"`

	// Game state (zero in lobby).
	Role            Role   `json:"role,omitempty"`
	Alive           bool   `json:"alive"`
	RoleConfirmed   bool   `json:"role_confirmed"`
	EliminatedRound int    `json:"eliminated_round,omitempty"`
	EliminatedCause string `json:"eliminated_cause,omitempty"` // "night" | "vote"
}

// IsPlayer reports whether the member takes part in the game (not the host).
func (m *Member) IsPlayer() bool { return !m.IsHost }

// Announcement is a public log entry. Detail is visible to the host only.
type Announcement struct {
	Round        int          `json:"round"`
	Type         string       `json:"type"` // night_result | vote_result | revote | game_over | game_aborted
	Text         string       `json:"text"`
	EliminatedID *int64       `json:"eliminated_id,omitempty"`
	RevealedRole Role         `json:"revealed_role,omitempty"`
	Tally        []TallyEntry `json:"tally,omitempty"`
	Candidates   []int64      `json:"candidates,omitempty"`
	Winner       Side         `json:"winner,omitempty"`
	At           time.Time    `json:"at"`
	Detail       *HostDetail  `json:"detail,omitempty"`
}

type TallyEntry struct {
	UserID int64 `json:"user_id"`
	Votes  int   `json:"votes"`
}

// HostDetail is the private part of a phase result shown to the host.
type HostDetail struct {
	MafiaTargets map[int64]int64 `json:"mafia_targets,omitempty"`
	Heals        map[int64]int64 `json:"heals,omitempty"`
	Votes        map[int64]int64 `json:"votes,omitempty"`
	MafiaChoice  *int64          `json:"mafia_choice,omitempty"`
	Saved        bool            `json:"saved,omitempty"`
}

// Game is the state of one match.
type Game struct {
	ID        int64      `json:"id"`
	Status    GameStatus `json:"status"`
	Phase     Phase      `json:"phase"`
	Round     int        `json:"round"`
	StartedAt time.Time  `json:"started_at"`
	EndedAt   time.Time  `json:"ended_at,omitempty"`
	Winner    Side       `json:"winner,omitempty"`

	PhaseStartedAt time.Time `json:"phase_started_at"`
	PhaseEndsAt    time.Time `json:"phase_ends_at,omitempty"` // zero = no timer

	Paused            bool        `json:"paused"`
	PauseReason       PauseReason `json:"pause_reason,omitempty"`
	PausedRemainingMs int64       `json:"paused_remaining_ms,omitempty"`
	PausedAt          time.Time   `json:"paused_at,omitempty"` // when the current pause reason started
	// Disconnected players the owner chose to continue without.
	IgnoreDisconnected map[int64]bool `json:"ignore_disconnected,omitempty"`

	MafiaTargets     map[int64]int64 `json:"mafia_targets,omitempty"` // mafia -> target
	Heals            map[int64]int64 `json:"heals,omitempty"`         // doctor -> target
	Votes            map[int64]int64 `json:"votes,omitempty"`         // voter -> target
	RevoteCandidates []int64         `json:"revote_candidates,omitempty"`
	// Public "pointing fingers" during the day: suspector -> suspect.
	Suspicions map[int64]int64 `json:"suspicions,omitempty"`

	Log          []Announcement `json:"log"`
	HistorySaved bool           `json:"history_saved"`
}

// Room is the whole authoritative state of a room. It is serialized as a
// JSON snapshot for persistence.
type Room struct {
	ID        int64      `json:"id"`
	Code      string     `json:"code"`
	OwnerID   int64      `json:"owner_id"`
	OwnerMode OwnerMode  `json:"owner_mode"`
	Status    RoomStatus `json:"status"`
	Settings  Settings   `json:"settings"`
	Members   []*Member  `json:"members"`
	Game      *Game      `json:"game,omitempty"`
	Version   int64      `json:"version"`
	CreatedAt time.Time  `json:"created_at"`
}

// IsActive reports whether the room still accepts commands that change it.
func (r *Room) IsActive() bool { return r.Status == RoomLobby || r.Status == RoomPlaying }
