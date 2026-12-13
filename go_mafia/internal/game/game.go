package game

import (
	"fmt"
	"sort"
	"time"
)

func (r *Room) activeGame() (*Game, error) {
	if r.Status != RoomPlaying || r.Game == nil || r.Game.Status != GameActive {
		return nil, ErrGameNotActive
	}
	return r.Game, nil
}

// actingPlayer validates that uid is an alive player in an active, unpaused game.
func (r *Room) actingPlayer(uid int64) (*Game, *Member, error) {
	m := r.Member(uid)
	if m == nil {
		return nil, nil, ErrNotMember
	}
	g, err := r.activeGame()
	if err != nil {
		return nil, nil, err
	}
	if g.Paused {
		return nil, nil, ErrGamePaused
	}
	if !m.IsPlayer() {
		return nil, nil, ErrNotPlayer
	}
	if !m.Alive {
		return nil, nil, ErrNotAlive
	}
	return g, m, nil
}

func (r *Room) alivePlayer(uid int64) *Member {
	m := r.Member(uid)
	if m == nil || !m.IsPlayer() || !m.Alive {
		return nil
	}
	return m
}

func (r *Room) duration(p Phase) time.Duration {
	s := r.Settings
	switch p {
	case PhaseNight:
		return time.Duration(s.NightSeconds) * time.Second
	case PhaseDay:
		return time.Duration(s.DiscussionSeconds) * time.Second
	case PhaseVote:
		return time.Duration(s.VoteSeconds) * time.Second
	case PhaseRevote:
		return time.Duration(s.RevoteSeconds) * time.Second
	}
	return 0
}

func (r *Room) setPhase(p Phase, now time.Time) {
	g := r.Game
	g.Phase = p
	g.PhaseStartedAt = now
	if d := r.duration(p); d > 0 {
		g.PhaseEndsAt = now.Add(d)
	} else {
		g.PhaseEndsAt = time.Time{}
	}
}

// ---------------------------------------------------------------- commands

// ConfirmRole marks that the player has seen their role. When every connected
// player has confirmed, the first night starts.
func (r *Room) ConfirmRole(uid int64, now time.Time) error {
	g, m, err := r.actingPlayer(uid)
	if err != nil {
		return err
	}
	if g.Phase != PhaseRoleReveal {
		return ErrWrongPhase
	}
	m.RoleConfirmed = true
	r.checkEarlyCompletion(now)
	return nil
}

// NightAction records a mafia kill vote or a doctor heal. The last choice wins.
func (r *Room) NightAction(uid, target int64, now time.Time) error {
	g, m, err := r.actingPlayer(uid)
	if err != nil {
		return err
	}
	if g.Phase != PhaseNight {
		return ErrWrongPhase
	}
	t := r.alivePlayer(target)
	if t == nil {
		return newErr(CodeInvalidTarget, "Цель должна быть живым игроком")
	}
	switch m.Role {
	case RoleMafia:
		if t.Role == RoleMafia {
			return newErr(CodeInvalidTarget, "Мафия не может выбрать своего союзника")
		}
		if g.MafiaTargets == nil {
			g.MafiaTargets = map[int64]int64{}
		}
		g.MafiaTargets[uid] = target
	case RoleDoctor:
		if g.Heals == nil {
			g.Heals = map[int64]int64{}
		}
		g.Heals[uid] = target
	default:
		return newErr(CodeNoAction, "У вашей роли нет ночного действия")
	}
	r.checkEarlyCompletion(now)
	return nil
}

// Vote records a day vote. The last choice wins.
func (r *Room) Vote(uid, target int64, now time.Time) error {
	g, _, err := r.actingPlayer(uid)
	if err != nil {
		return err
	}
	if g.Phase != PhaseVote && g.Phase != PhaseRevote {
		return ErrWrongPhase
	}
	if target == uid {
		return newErr(CodeInvalidTarget, "Нельзя голосовать за себя")
	}
	if r.alivePlayer(target) == nil {
		return newErr(CodeInvalidTarget, "Голосовать можно только за живого игрока")
	}
	if g.Phase == PhaseRevote && !containsID(g.RevoteCandidates, target) {
		return newErr(CodeInvalidTarget, "В повторном туре можно голосовать только за лидеров первого тура")
	}
	if g.Votes == nil {
		g.Votes = map[int64]int64{}
	}
	g.Votes[uid] = target
	r.checkEarlyCompletion(now)
	return nil
}

// Suspect publicly points at a player during the day (discussion and
// voting). It does not affect the vote; it shows the town's mood.
// target 0 removes the mark.
func (r *Room) Suspect(uid, target int64) error {
	g, _, err := r.actingPlayer(uid)
	if err != nil {
		return err
	}
	// Only during the discussion: in the vote phase a public finger could
	// reveal intended votes, which FR-VOTE-06 forbids.
	if g.Phase != PhaseDay {
		return newErr(CodeWrongPhase, "Подозревать можно только во время обсуждения")
	}
	if prev, ok := g.Suspicions[uid]; (target == 0 && !ok) || (ok && prev == target) {
		return ErrNoChange
	}
	if target == 0 {
		delete(g.Suspicions, uid)
		return nil
	}
	if target == uid {
		return newErr(CodeInvalidTarget, "Нельзя подозревать самого себя")
	}
	if r.alivePlayer(target) == nil {
		return newErr(CodeInvalidTarget, "Подозревать можно только живого игрока")
	}
	if g.Suspicions == nil {
		g.Suspicions = map[int64]int64{}
	}
	g.Suspicions[uid] = target
	return nil
}

// EndPhase lets the owner finish the current phase early.
func (r *Room) EndPhase(actor int64, now time.Time) error {
	if err := r.requireOwner(actor); err != nil {
		return err
	}
	g, err := r.activeGame()
	if err != nil {
		return err
	}
	if g.Paused {
		return ErrGamePaused
	}
	r.advance(now)
	return nil
}

func (r *Room) Pause(actor int64, now time.Time) error {
	if err := r.requireOwner(actor); err != nil {
		return err
	}
	g, err := r.activeGame()
	if err != nil {
		return err
	}
	if g.Paused {
		if g.PauseReason == PauseManual {
			return ErrAlreadyPaused
		}
		g.PauseReason = PauseManual
		return nil
	}
	g.pause(PauseManual, now)
	return nil
}

// Resume continues the game. If the game was paused because of disconnected
// players, the owner chooses to continue without them: their actions in the
// current phase count as missing.
func (r *Room) Resume(actor int64, now time.Time) error {
	if err := r.requireOwner(actor); err != nil {
		return err
	}
	g, err := r.activeGame()
	if err != nil {
		return err
	}
	if !g.Paused {
		return ErrNotPaused
	}
	// Continuing without offline players is an answer to the disconnect
	// pause only. Resuming a manual pause first re-checks connections, so a
	// player who dropped during a break triggers the disconnect pause.
	if g.PauseReason == PausePlayerDisconnected {
		for _, p := range r.Players() {
			if p.Alive && !p.Connected {
				if g.IgnoreDisconnected == nil {
					g.IgnoreDisconnected = map[int64]bool{}
				}
				g.IgnoreDisconnected[p.UserID] = true
			}
		}
	}
	g.resume(now)
	r.autoPause(now)
	if !g.Paused {
		r.checkEarlyCompletion(now)
	}
	return nil
}

// Finish aborts the game (owner only, requires explicit confirmation).
func (r *Room) Finish(actor int64, confirm bool, now time.Time) error {
	if err := r.requireOwner(actor); err != nil {
		return err
	}
	g, err := r.activeGame()
	if err != nil {
		return err
	}
	if !confirm {
		return ErrConfirmRequired
	}
	g.Status = GameAborted
	g.Phase = PhaseAborted
	g.EndedAt = now
	g.Paused = false
	g.PauseReason = PauseNone
	g.PhaseEndsAt = time.Time{}
	g.Log = append(g.Log, Announcement{Round: g.Round, Type: "game_aborted", Text: "Создатель завершил партию досрочно", At: now})
	r.Status = RoomFinished
	return nil
}

// OwnerGoneFor reports how long a running game has been paused waiting for
// its offline owner (0 if it is not).
func (r *Room) OwnerGoneFor(now time.Time) (time.Duration, bool) {
	g := r.Game
	if r.Status != RoomPlaying || g == nil || g.Status != GameActive || !g.Paused ||
		g.PauseReason != PauseOwnerDisconnected || g.PausedAt.IsZero() {
		return 0, false
	}
	return now.Sub(g.PausedAt), true
}

// Abandon aborts a game whose owner did not come back.
func (r *Room) Abandon(now time.Time) error {
	g, err := r.activeGame()
	if err != nil {
		return err
	}
	if !g.Paused || g.PauseReason != PauseOwnerDisconnected {
		return newErr(CodeWrongPhase, "Создатель в игре")
	}
	g.Status = GameAborted
	g.Phase = PhaseAborted
	g.EndedAt = now
	g.Paused = false
	g.PauseReason = PauseNone
	g.PhaseEndsAt = time.Time{}
	g.Log = append(g.Log, Announcement{Round: g.Round, Type: "game_aborted", Text: "Создатель не вернулся — партия прервана", At: now})
	r.Status = RoomFinished
	return nil
}

// SetConnected updates the connection flag and pauses/resumes the game as
// required by the disconnect rules.
func (r *Room) SetConnected(uid int64, connected bool, now time.Time) {
	m := r.Member(uid)
	if m == nil {
		return
	}
	m.Connected = connected
	g := r.Game
	if r.Status != RoomPlaying || g == nil || g.Status != GameActive {
		return
	}
	if connected && g.IgnoreDisconnected != nil {
		delete(g.IgnoreDisconnected, uid)
	}
	r.autoPause(now)
	if !g.Paused {
		r.checkEarlyCompletion(now)
	}
}

// Tick resolves the current phase if its deadline has passed.
// It returns true if the state changed.
func (r *Room) Tick(now time.Time) bool {
	d, ok := r.NextDeadline()
	if !ok || now.Before(d) {
		return false
	}
	r.advance(now)
	return true
}

// NextDeadline returns when the current phase expires (if it is timed and running).
func (r *Room) NextDeadline() (time.Time, bool) {
	g := r.Game
	if r.Status != RoomPlaying || g == nil || g.Status != GameActive || g.Paused || g.PhaseEndsAt.IsZero() {
		return time.Time{}, false
	}
	return g.PhaseEndsAt, true
}

// ---------------------------------------------------------------- pause

func (g *Game) pause(reason PauseReason, now time.Time) {
	g.Paused = true
	g.PauseReason = reason
	g.PausedAt = now
	if !g.PhaseEndsAt.IsZero() {
		rem := g.PhaseEndsAt.Sub(now)
		if rem < 0 {
			rem = 0
		}
		g.PausedRemainingMs = rem.Milliseconds()
	}
}

func (g *Game) resume(now time.Time) {
	g.Paused = false
	g.PauseReason = PauseNone
	if !g.PhaseEndsAt.IsZero() {
		g.PhaseEndsAt = now.Add(time.Duration(g.PausedRemainingMs) * time.Millisecond)
	}
	g.PausedRemainingMs = 0
	g.PausedAt = time.Time{}
}

// autoPause applies disconnect rules: the game is paused while the owner is
// offline, or while an alive player is offline and the owner has not chosen
// to continue without them. Auto pauses lift themselves once resolved;
// manual pauses are only lifted by the owner.
func (r *Room) autoPause(now time.Time) {
	g := r.Game
	if g == nil || g.Status != GameActive {
		return
	}
	if g.Paused && g.PauseReason == PauseManual {
		return
	}
	reason := PauseNone
	if owner := r.Member(r.OwnerID); owner == nil || !owner.Connected {
		reason = PauseOwnerDisconnected
	} else {
		for _, p := range r.Players() {
			if p.Alive && !p.Connected && !g.IgnoreDisconnected[p.UserID] {
				reason = PausePlayerDisconnected
				break
			}
		}
	}
	switch {
	case reason != PauseNone && !g.Paused:
		g.pause(reason, now)
	case reason != PauseNone:
		if g.PauseReason != reason {
			g.PauseReason = reason
			g.PausedAt = now
		}
	case g.Paused:
		g.resume(now)
	}
}

// ---------------------------------------------------------------- flow

// checkEarlyCompletion ends the phase when every connected participant who
// must act has acted.
func (r *Room) checkEarlyCompletion(now time.Time) {
	g := r.Game
	if g == nil || g.Status != GameActive || g.Paused {
		return
	}
	switch g.Phase {
	case PhaseRoleReveal:
		for _, p := range r.Players() {
			if p.Connected && !p.RoleConfirmed {
				return
			}
		}
	case PhaseNight:
		required := 0
		for _, p := range r.Players() {
			if !p.Alive || !p.Connected {
				continue
			}
			switch p.Role {
			case RoleMafia:
				required++
				if _, ok := g.MafiaTargets[p.UserID]; !ok {
					return
				}
			case RoleDoctor:
				required++
				if _, ok := g.Heals[p.UserID]; !ok {
					return
				}
			}
		}
		if required == 0 {
			return
		}
	case PhaseVote, PhaseRevote:
		required := 0
		for _, p := range r.Players() {
			if !p.Alive || !p.Connected {
				continue
			}
			required++
			if _, ok := g.Votes[p.UserID]; !ok {
				return
			}
		}
		if required == 0 {
			return
		}
	default:
		return
	}
	r.advance(now)
}

// advance resolves the current phase and moves to the next one.
func (r *Room) advance(now time.Time) {
	g := r.Game
	switch g.Phase {
	case PhaseRoleReveal:
		r.beginNight(now)
	case PhaseNight:
		r.resolveNight(now)
	case PhaseDay:
		g.Votes = nil
		g.RevoteCandidates = nil
		r.setPhase(PhaseVote, now)
	case PhaseVote, PhaseRevote:
		r.resolveVote(now)
	}
}

func (r *Room) beginNight(now time.Time) {
	g := r.Game
	g.Round++
	g.Suspicions = nil
	g.MafiaTargets = nil
	g.Heals = nil
	g.Votes = nil
	g.RevoteCandidates = nil
	r.setPhase(PhaseNight, now)
}

// ResolveMafiaTarget returns the player with the strictly highest number of
// mafia votes. A tie (or no votes) means no kill.
func ResolveMafiaTarget(targets map[int64]int64) (int64, bool) {
	counts := map[int64]int{}
	for _, t := range targets {
		counts[t]++
	}
	leaders, max := Leaders(counts)
	if max == 0 || len(leaders) != 1 {
		return 0, false
	}
	return leaders[0], true
}

// Leaders returns the IDs with the maximum count (sorted) and that count.
func Leaders(counts map[int64]int) ([]int64, int) {
	max := 0
	var leaders []int64
	for id, c := range counts {
		switch {
		case c > max:
			max = c
			leaders = []int64{id}
		case c == max && c > 0:
			leaders = append(leaders, id)
		}
	}
	sort.Slice(leaders, func(i, j int) bool { return leaders[i] < leaders[j] })
	return leaders, max
}

func (r *Room) resolveNight(now time.Time) {
	g := r.Game
	// Only choices of players who are still alive with the right role count.
	kills := map[int64]int64{}
	for actor, t := range g.MafiaTargets {
		if m := r.alivePlayer(actor); m != nil && m.Role == RoleMafia && r.alivePlayer(t) != nil {
			kills[actor] = t
		}
	}
	heals := map[int64]int64{}
	healed := map[int64]bool{}
	for actor, t := range g.Heals {
		if m := r.alivePlayer(actor); m != nil && m.Role == RoleDoctor {
			heals[actor] = t
			healed[t] = true
		}
	}
	ann := Announcement{
		Round:  g.Round,
		Type:   "night_result",
		At:     now,
		Detail: &HostDetail{MafiaTargets: kills, Heals: heals},
	}
	target, ok := ResolveMafiaTarget(kills)
	switch {
	case ok && healed[target]:
		ann.Detail.MafiaChoice = ptr(target)
		ann.Detail.Saved = true
		ann.Text = "Этой ночью никто не выбыл"
	case ok:
		ann.Detail.MafiaChoice = ptr(target)
		victim := r.Member(target)
		r.eliminate(victim, "night", g.Round)
		ann.EliminatedID = ptr(target)
		ann.Text = fmt.Sprintf("Этой ночью выбыл(а) %s", victim.Name)
		if r.Settings.RevealRoleOnDeath {
			ann.RevealedRole = victim.Role
		}
	default:
		ann.Text = "Этой ночью никто не выбыл"
	}
	g.Log = append(g.Log, ann)
	g.MafiaTargets = nil
	g.Heals = nil
	if r.checkWin(now) {
		return
	}
	r.setPhase(PhaseDay, now)
}

func (r *Room) resolveVote(now time.Time) {
	g := r.Game
	revote := g.Phase == PhaseRevote
	counts := map[int64]int{}
	votes := map[int64]int64{}
	for voter, t := range g.Votes {
		if r.alivePlayer(voter) == nil || r.alivePlayer(t) == nil {
			continue
		}
		if revote && !containsID(g.RevoteCandidates, t) {
			continue
		}
		votes[voter] = t
		counts[t]++
	}
	tally := make([]TallyEntry, 0, len(counts))
	for id, c := range counts {
		tally = append(tally, TallyEntry{UserID: id, Votes: c})
	}
	sort.Slice(tally, func(i, j int) bool {
		if tally[i].Votes != tally[j].Votes {
			return tally[i].Votes > tally[j].Votes
		}
		return tally[i].UserID < tally[j].UserID
	})
	leaders, max := Leaders(counts)
	ann := Announcement{
		Round:  g.Round,
		Type:   "vote_result",
		Tally:  tally,
		At:     now,
		Detail: &HostDetail{Votes: votes},
	}
	g.Votes = nil
	switch {
	case max == 0:
		ann.Text = "Голосов не подано — никто не выбыл"
	case len(leaders) == 1:
		victim := r.Member(leaders[0])
		r.eliminate(victim, "vote", g.Round)
		ann.EliminatedID = ptr(victim.UserID)
		ann.Text = fmt.Sprintf("По итогам голосования выбыл(а) %s", victim.Name)
		if r.Settings.RevealRoleOnDeath {
			ann.RevealedRole = victim.Role
		}
	case !revote:
		ann.Type = "revote"
		ann.Candidates = leaders
		ann.Text = "Ничья — повторное голосование между лидерами"
		g.Log = append(g.Log, ann)
		g.RevoteCandidates = leaders
		r.setPhase(PhaseRevote, now)
		return
	default:
		ann.Text = "Повторное голосование закончилось ничьей — никто не выбыл"
	}
	g.Log = append(g.Log, ann)
	g.RevoteCandidates = nil
	if r.checkWin(now) {
		return
	}
	r.beginNight(now)
}

func (r *Room) eliminate(m *Member, cause string, round int) {
	m.Alive = false
	if g := r.Game; g != nil {
		// The dead neither point nor get pointed at.
		delete(g.Suspicions, m.UserID)
		for k, t := range g.Suspicions {
			if t == m.UserID {
				delete(g.Suspicions, k)
			}
		}
	}
	m.EliminatedCause = cause
	m.EliminatedRound = round
}

// CheckWinner evaluates the win conditions over the current players.
func (r *Room) CheckWinner() Side {
	mafia, others := 0, 0
	for _, p := range r.Players() {
		if !p.Alive {
			continue
		}
		if p.Role == RoleMafia {
			mafia++
		} else {
			others++
		}
	}
	switch {
	case mafia == 0:
		return SideTown
	case mafia >= others:
		return SideMafia
	}
	return SideNone
}

func (r *Room) checkWin(now time.Time) bool {
	w := r.CheckWinner()
	if w == SideNone {
		return false
	}
	g := r.Game
	g.Status = GameFinished
	g.Phase = PhaseFinished
	g.Winner = w
	g.EndedAt = now
	g.PhaseStartedAt = now
	g.PhaseEndsAt = time.Time{}
	g.Paused = false
	g.PauseReason = PauseNone
	text := "Победили мирные жители"
	if w == SideMafia {
		text = "Победила мафия"
	}
	g.Log = append(g.Log, Announcement{Round: g.Round, Type: "game_over", Text: text, Winner: w, At: now})
	r.Status = RoomFinished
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

func ptr[T any](v T) *T { return &v }
