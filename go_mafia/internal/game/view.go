package game

import (
	"sort"
	"time"
)

// View is the personalized room state sent to a single user. It never
// contains roles or actions the user is not allowed to see.
type View struct {
	Room       RoomInfo     `json:"room"`
	Me         MeInfo       `json:"me"`
	Players    []PlayerView `json:"players"`
	Game       *GameView    `json:"game,omitempty"`
	ServerTime time.Time    `json:"server_time"`
}

type RoomInfo struct {
	ID         int64      `json:"id"`
	Code       string     `json:"code"`
	OwnerID    int64      `json:"owner_id"`
	OwnerMode  OwnerMode  `json:"owner_mode"`
	Status     RoomStatus `json:"status"`
	Settings   Settings   `json:"settings"`
	Version    int64      `json:"version"`
	PlayerCnt  int        `json:"player_count"`
	CanStart   bool       `json:"can_start"`
	CanRematch bool       `json:"can_rematch"`          // owner, after the game
	InviteURL  string     `json:"invite_url,omitempty"` // filled by the hub (deep link / QR)
	StartError *Error     `json:"start_error,omitempty"`
}

type MeInfo struct {
	UserID          int64   `json:"user_id"`
	Name            string  `json:"name"`
	IsOwner         bool    `json:"is_owner"`
	IsHost          bool    `json:"is_host"`
	Role            Role    `json:"role,omitempty"`
	RoleTitle       string  `json:"role_title,omitempty"`
	RoleDescription string  `json:"role_description,omitempty"`
	Alive           bool    `json:"alive"`
	RoleConfirmed   bool    `json:"role_confirmed"`
	Action          *Action `json:"action,omitempty"`
	Hint            string  `json:"hint,omitempty"`
	Result          string  `json:"result,omitempty"` // win | lose | aborted | host (after the game)
}

// Action describes what the user can do right now.
type Action struct {
	Type     string  `json:"type"` // confirm_role | night_kill | heal | vote
	Targets  []int64 `json:"targets,omitempty"`
	Selected *int64  `json:"selected,omitempty"`
	Done     bool    `json:"done"`
}

type PlayerView struct {
	UserID          int64  `json:"user_id"`
	Name            string `json:"name"`
	IsOwner         bool   `json:"is_owner"`
	IsHost          bool   `json:"is_host"`
	Connected       bool   `json:"connected"`
	Status          string `json:"status"` // in_lobby | alive | eliminated | host
	Alive           bool   `json:"alive"`
	Role            Role   `json:"role,omitempty"` // only when visible to the viewer
	RoleConfirmed   bool   `json:"role_confirmed"`
	EliminatedRound int    `json:"eliminated_round,omitempty"`
	EliminatedCause string `json:"eliminated_cause,omitempty"`
}

type Suspicion struct {
	TargetID int64   `json:"target_id"`
	By       []int64 `json:"by"`
}

func suspicionList(m map[int64]int64) []Suspicion {
	by := map[int64][]int64{}
	for who, t := range m {
		by[t] = append(by[t], who)
	}
	out := make([]Suspicion, 0, len(by))
	for t, ids := range by {
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		out = append(out, Suspicion{TargetID: t, By: ids})
	}
	sort.Slice(out, func(i, j int) bool {
		if len(out[i].By) != len(out[j].By) {
			return len(out[i].By) > len(out[j].By)
		}
		return out[i].TargetID < out[j].TargetID
	})
	return out
}

type GameView struct {
	ID               int64           `json:"id"`
	Status           GameStatus      `json:"status"`
	Phase            Phase           `json:"phase"`
	Round            int             `json:"round"`
	PhaseStartedAt   time.Time       `json:"phase_started_at"`
	PhaseEndsAt      *time.Time      `json:"phase_ends_at,omitempty"`
	RemainingMs      int64           `json:"remaining_ms"`
	Paused           bool            `json:"paused"`
	PauseReason      PauseReason     `json:"pause_reason,omitempty"`
	RevoteCandidates []int64         `json:"revote_candidates,omitempty"`
	Winner           Side            `json:"winner,omitempty"`
	StartedAt        time.Time       `json:"started_at"`
	EndedAt          *time.Time      `json:"ended_at,omitempty"`
	Log              []Announcement  `json:"log"`
	MafiaTargets     map[int64]int64 `json:"mafia_targets,omitempty"` // mafia and host only
	Heals            map[int64]int64 `json:"heals,omitempty"`         // host only
	Votes            map[int64]int64 `json:"votes,omitempty"`         // host only, current round
	// Suspicions: who publicly points at whom today, most suspected first.
	Suspicions []Suspicion `json:"suspicions,omitempty"`
	// Chronicle: the full story and awards, only after the game is over.
	Chronicle *Chronicle `json:"chronicle,omitempty"`
	// Narration is the host's voice for this moment (same for everybody,
	// suitable for text-to-speech).
	Narration string `json:"narration,omitempty"`
	// Number of players who already voted / acted (no identities).
	ActedCount int `json:"acted_count"`
}

var roleTitles = map[Role]string{
	RoleMafia:    "Мафия",
	RoleDoctor:   "Доктор",
	RoleCivilian: "Мирный житель",
}

var roleDescriptions = map[Role]string{
	RoleMafia:    "Ночью вместе с другими мафиози выберите, кого устранить. Днём не выдавайте себя и голосуйте против мирных.",
	RoleDoctor:   "Ночью выберите, кого вылечить. Можно лечить себя и одного и того же игрока несколько ночей подряд.",
	RoleCivilian: "Ночью у вас нет действия. Днём обсуждайте и голосуйте, чтобы вычислить мафию.",
}

func RoleTitle(r Role) string { return roleTitles[r] }

// canSeeRole reports whether viewer may see subject's role.
func (r *Room) canSeeRole(viewer, subject *Member) bool {
	if r.Game == nil || subject.Role == RoleNone {
		return false
	}
	switch {
	case viewer.UserID == subject.UserID:
		return true
	case r.Game.Status != GameActive:
		return true // game is over: everything is revealed
	case viewer.IsHost:
		return true
	case viewer.Role == RoleMafia && subject.Role == RoleMafia:
		return true
	case !subject.Alive && r.Settings.RevealRoleOnDeath:
		return true
	}
	return false
}

// ViewFor builds the personalized state for uid. ok is false if uid is not a member.
func (r *Room) ViewFor(uid int64, now time.Time) (View, bool) {
	me := r.Member(uid)
	if me == nil {
		return View{}, false
	}
	isHost := me.IsHost
	v := View{
		Room: RoomInfo{
			ID:        r.ID,
			Code:      r.Code,
			OwnerID:   r.OwnerID,
			OwnerMode: r.OwnerMode,
			Status:    r.Status,
			Settings:  r.Settings,
			Version:   r.Version,
			PlayerCnt: len(r.Players()),
		},
		ServerTime: now,
	}
	v.Room.CanRematch = r.Status == RoomFinished && r.Game != nil && uid == r.OwnerID
	if r.Status == RoomLobby {
		if err := r.startError(); err != nil {
			v.Room.StartError = err
		} else {
			v.Room.CanStart = true
		}
	}
	for _, m := range r.Members {
		pv := PlayerView{
			UserID:          m.UserID,
			Name:            m.Name,
			IsOwner:         m.UserID == r.OwnerID,
			IsHost:          m.IsHost,
			Connected:       m.Connected,
			Alive:           m.Alive,
			RoleConfirmed:   m.RoleConfirmed,
			EliminatedRound: m.EliminatedRound,
			EliminatedCause: m.EliminatedCause,
		}
		switch {
		case m.IsHost:
			pv.Status = "host"
		case r.Game == nil:
			pv.Status = "in_lobby"
		case m.Alive:
			pv.Status = "alive"
		default:
			pv.Status = "eliminated"
		}
		if r.canSeeRole(me, m) {
			pv.Role = m.Role
		}
		v.Players = append(v.Players, pv)
	}

	v.Me = MeInfo{
		UserID:        me.UserID,
		Name:          me.Name,
		IsOwner:       me.UserID == r.OwnerID,
		IsHost:        isHost,
		Role:          me.Role,
		Alive:         me.Alive,
		RoleConfirmed: me.RoleConfirmed,
	}
	if me.Role != RoleNone {
		v.Me.RoleTitle = roleTitles[me.Role]
		v.Me.RoleDescription = roleDescriptions[me.Role]
	}

	g := r.Game
	if g == nil {
		if r.Status == RoomLobby {
			if v.Me.IsOwner {
				v.Me.Hint = "Настройте роли и запустите игру, когда все подключатся"
			} else {
				v.Me.Hint = "Ожидайте, пока создатель запустит игру"
			}
		}
		return v, true
	}

	gv := &GameView{
		ID:               g.ID,
		Status:           g.Status,
		Phase:            g.Phase,
		Round:            g.Round,
		PhaseStartedAt:   g.PhaseStartedAt,
		Paused:           g.Paused,
		PauseReason:      g.PauseReason,
		RevoteCandidates: g.RevoteCandidates,
		Winner:           g.Winner,
		StartedAt:        g.StartedAt,
	}
	if !g.EndedAt.IsZero() {
		gv.EndedAt = ptr(g.EndedAt)
	}
	if !g.PhaseEndsAt.IsZero() {
		if g.Paused {
			gv.RemainingMs = g.PausedRemainingMs
			gv.PhaseEndsAt = ptr(now.Add(time.Duration(g.PausedRemainingMs) * time.Millisecond))
		} else {
			gv.PhaseEndsAt = ptr(g.PhaseEndsAt)
			if rem := g.PhaseEndsAt.Sub(now).Milliseconds(); rem > 0 {
				gv.RemainingMs = rem
			}
		}
	}
	// Public log; private details only for the host.
	gv.Log = make([]Announcement, len(g.Log))
	for i, a := range g.Log {
		if !isHost {
			a.Detail = nil
		}
		gv.Log[i] = a
	}
	switch g.Phase {
	case PhaseNight:
		// Public night progress would leak how many special roles are alive.
		if isHost {
			gv.ActedCount = len(g.MafiaTargets) + len(g.Heals)
		}
	case PhaseVote, PhaseRevote:
		gv.ActedCount = len(g.Votes)
	case PhaseRoleReveal:
		for _, p := range r.Players() {
			if p.RoleConfirmed {
				gv.ActedCount++
			}
		}
	}
	if isHost {
		gv.MafiaTargets = copyMap(g.MafiaTargets)
		gv.Heals = copyMap(g.Heals)
		gv.Votes = copyMap(g.Votes)
	} else if me.Role == RoleMafia && g.Status == GameActive {
		gv.MafiaTargets = copyMap(g.MafiaTargets)
	}
	gv.Narration = r.Narration()
	if len(g.Suspicions) > 0 {
		gv.Suspicions = suspicionList(g.Suspicions)
	}
	gv.Chronicle = r.Chronicle()
	v.Game = gv

	r.fillAction(&v.Me, me)
	if g.Status != GameActive {
		v.Me.Result = r.PersonalResult(me)
	}
	return v, true
}

func (r *Room) startError() *Error {
	n := len(r.Players())
	if n < MinPlayers {
		return errf(CodeNotEnoughPlayers, "Для старта нужно минимум %d игроков, сейчас %d", MinPlayers, n).withField("players")
	}
	return ValidateComposition(r.Settings.MafiaCount, r.Settings.DoctorCount, n)
}

func (r *Room) fillAction(mi *MeInfo, me *Member) {
	g := r.Game
	if g.Status != GameActive {
		switch g.Status {
		case GameFinished:
			mi.Hint = "Партия завершена"
		case GameAborted:
			mi.Hint = "Партия прервана создателем"
		}
		return
	}
	if g.Paused {
		switch g.PauseReason {
		case PauseOwnerDisconnected:
			mi.Hint = "Пауза: создатель отключился, ждём его возвращения"
		case PausePlayerDisconnected:
			if mi.IsOwner {
				mi.Hint = "Пауза: игрок отключился. Дождитесь его или продолжите без него"
			} else {
				mi.Hint = "Пауза: игрок отключился, ждём решения создателя"
			}
		default:
			mi.Hint = "Игра на паузе"
		}
		return
	}
	if me.IsHost {
		mi.Hint = "Вы ведущий: наблюдайте за ходом игры и управляйте фазами"
		return
	}
	if !me.Alive {
		mi.Hint = "Вы выбыли и наблюдаете за игрой"
		return
	}
	alive := func(filter func(*Member) bool) []int64 {
		var ids []int64
		for _, p := range r.Players() {
			if p.Alive && filter(p) {
				ids = append(ids, p.UserID)
			}
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		return ids
	}
	selected := func(m map[int64]int64) (*int64, bool) {
		if t, ok := m[me.UserID]; ok {
			return ptr(t), true
		}
		return nil, false
	}
	switch g.Phase {
	case PhaseRoleReveal:
		mi.Action = &Action{Type: "confirm_role", Done: me.RoleConfirmed}
		if me.RoleConfirmed {
			mi.Hint = "Ждём, пока остальные посмотрят свои роли"
		} else {
			mi.Hint = "Посмотрите свою роль и подтвердите"
		}
	case PhaseNight:
		switch me.Role {
		case RoleMafia:
			sel, done := selected(g.MafiaTargets)
			mi.Action = &Action{Type: "night_kill", Targets: alive(func(p *Member) bool { return p.Role != RoleMafia }), Selected: sel, Done: done}
			mi.Hint = "Выберите, кого устранить этой ночью"
		case RoleDoctor:
			sel, done := selected(g.Heals)
			mi.Action = &Action{Type: "heal", Targets: alive(func(*Member) bool { return true }), Selected: sel, Done: done}
			mi.Hint = "Выберите, кого вылечить этой ночью"
		default:
			mi.Hint = "Ночь. Ожидайте утра"
		}
	case PhaseDay:
		mi.Hint = "Обсуждение. Голосование начнётся после таймера"
	case PhaseVote, PhaseRevote:
		sel, done := selected(g.Votes)
		filter := func(p *Member) bool { return p.UserID != me.UserID }
		if g.Phase == PhaseRevote {
			filter = func(p *Member) bool { return p.UserID != me.UserID && containsID(g.RevoteCandidates, p.UserID) }
		}
		mi.Action = &Action{Type: "vote", Targets: alive(filter), Selected: sel, Done: done}
		mi.Hint = "Проголосуйте за выбывание игрока"
	}
}

// PersonalResult returns win | lose | aborted | host for a finished game.
func (r *Room) PersonalResult(m *Member) string {
	g := r.Game
	switch {
	case g == nil:
		return ""
	case m.IsHost:
		return "host"
	case g.Status == GameAborted:
		return "aborted"
	case m.Role.Side() == g.Winner:
		return "win"
	default:
		return "lose"
	}
}

func copyMap(m map[int64]int64) map[int64]int64 {
	if len(m) == 0 {
		return nil
	}
	out := make(map[int64]int64, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// ---------------------------------------------------------------- history

type RosterEntry struct {
	UserID          int64  `json:"user_id"`
	Name            string `json:"name"`
	Role            Role   `json:"role,omitempty"`
	IsHost          bool   `json:"is_host"`
	Alive           bool   `json:"alive"`
	EliminatedRound int    `json:"eliminated_round,omitempty"`
	EliminatedCause string `json:"eliminated_cause,omitempty"`
}

// HistoryRecord is one participant's entry for a finished or aborted game.
type HistoryRecord struct {
	GameID          int64         `json:"game_id"`
	UserID          int64         `json:"user_id"`
	RoomCode        string        `json:"room_code"`
	Name            string        `json:"name"`
	Role            Role          `json:"role,omitempty"`
	Result          string        `json:"result"`
	Winner          Side          `json:"winner,omitempty"`
	Status          GameStatus    `json:"status"`
	Rounds          int           `json:"rounds"`
	StartedAt       time.Time     `json:"started_at"`
	EndedAt         time.Time     `json:"ended_at"`
	DurationSeconds int           `json:"duration_seconds"`
	Roster          []RosterEntry `json:"roster"`
	Chronicle       *Chronicle    `json:"chronicle,omitempty"`
}

// HistoryRecords builds history entries for every participant of an ended game.
func (r *Room) HistoryRecords() []HistoryRecord {
	g := r.Game
	if g == nil || g.Status == GameActive {
		return nil
	}
	roster := make([]RosterEntry, 0, len(r.Members))
	for _, m := range r.Members {
		roster = append(roster, RosterEntry{
			UserID: m.UserID, Name: m.Name, Role: m.Role, IsHost: m.IsHost, Alive: m.Alive,
			EliminatedRound: m.EliminatedRound, EliminatedCause: m.EliminatedCause,
		})
	}
	chron := r.Chronicle()
	out := make([]HistoryRecord, 0, len(r.Members))
	for _, m := range r.Members {
		out = append(out, HistoryRecord{
			GameID:          g.ID,
			UserID:          m.UserID,
			RoomCode:        r.Code,
			Name:            m.Name,
			Role:            m.Role,
			Result:          r.PersonalResult(m),
			Winner:          g.Winner,
			Status:          g.Status,
			Rounds:          g.Round,
			StartedAt:       g.StartedAt,
			EndedAt:         g.EndedAt,
			DurationSeconds: int(g.EndedAt.Sub(g.StartedAt).Round(time.Second).Seconds()),
			Roster:          roster,
			Chronicle:       chron,
		})
	}
	return out
}
