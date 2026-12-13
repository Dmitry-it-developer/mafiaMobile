package game

import (
	"math/rand/v2"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC)

// newGame builds a started game with players 1..len(roles) (owner = 1, plays)
// and the given roles, everyone connected, roles confirmed, first night begun.
func newGame(t *testing.T, roles ...Role) *Room {
	t.Helper()
	s := DefaultSettings(12)
	r, err := NewRoom("ABC123", 1, "Игрок1", ModePlayer, s, t0)
	if err != nil {
		t.Fatal(err)
	}
	for i := 2; i <= len(roles); i++ {
		if err := r.Join(int64(i), "Игрок"+string(rune('0'+i%10))+string(rune('A'+i)), t0); err != nil {
			t.Fatal(err)
		}
	}
	for _, m := range r.Members {
		m.Connected = true
	}
	mafia, doctors := 0, 0
	for _, role := range roles {
		switch role {
		case RoleMafia:
			mafia++
		case RoleDoctor:
			doctors++
		}
	}
	r.Settings.MafiaCount, r.Settings.DoctorCount = mafia, doctors
	if err := r.Start(1, rand.New(rand.NewPCG(1, 2)), t0); err != nil {
		t.Fatal(err)
	}
	for i, role := range roles {
		r.Member(int64(i + 1)).Role = role
	}
	for i := range roles {
		mustOK(t, r.ConfirmRole(int64(i+1), t0))
	}
	if r.Game.Phase != PhaseNight || r.Game.Round != 1 {
		t.Fatalf("expected night 1, got %s %d", r.Game.Phase, r.Game.Round)
	}
	return r
}

func mustOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func mustCode(t *testing.T, err error, code string) {
	t.Helper()
	if !IsCode(err, code) {
		t.Fatalf("expected error %q, got %v", code, err)
	}
}

func lastLog(r *Room) Announcement { return r.Game.Log[len(r.Game.Log)-1] }

// standard 6 players: 1,2 mafia; 3 doctor; 4,5,6 civilians.
func std(t *testing.T) *Room {
	return newGame(t, RoleMafia, RoleMafia, RoleDoctor, RoleCivilian, RoleCivilian, RoleCivilian)
}

// ---------------------------------------------------------------- settings / lobby

func TestValidateComposition(t *testing.T) {
	cases := []struct {
		mafia, doc, n int
		ok            bool
	}{
		{1, 1, 5, true},
		{2, 1, 5, true},
		{2, 2, 5, true}, // one civilian left
		{0, 1, 5, false},
		{1, 0, 5, false},
		{3, 1, 5, false}, // mafia >= others
		{2, 1, 4, false},
		{4, 2, 9, true},
		{5, 1, 10, false},
		{1, 4, 5, false}, // no civilian left
	}
	for _, c := range cases {
		err := ValidateComposition(c.mafia, c.doc, c.n)
		if (err == nil) != c.ok {
			t.Errorf("ValidateComposition(%d,%d,%d) = %v, want ok=%v", c.mafia, c.doc, c.n, err, c.ok)
		}
	}
}

func TestSettingsValidation(t *testing.T) {
	s := DefaultSettings(8)
	if s.NightSeconds != 60 || s.DiscussionSeconds != 180 || s.VoteSeconds != 60 || s.RevoteSeconds != 30 {
		t.Fatalf("bad defaults: %+v", s)
	}
	if e := s.Validate(); e != nil {
		t.Fatal(e)
	}
	bad := s
	bad.NightSeconds = 14
	mustCode(t, bad.Validate(), CodeInvalidSettings)
	bad = s
	bad.VoteSeconds = 601
	mustCode(t, bad.Validate(), CodeInvalidSettings)
	bad = s
	bad.MaxPlayers = 13
	mustCode(t, bad.Validate(), CodeInvalidSettings)
	bad = s
	bad.MafiaCount = 4
	mustCode(t, bad.Validate(), CodeInvalidRoles)
}

func TestNames(t *testing.T) {
	r, err := NewRoom("ABC123", 1, "  Аня  ", ModePlayer, DefaultSettings(5), t0)
	mustOK(t, err)
	if r.Member(1).Name != "Аня" {
		t.Fatalf("name not trimmed: %q", r.Member(1).Name)
	}
	mustCode(t, r.Join(2, "А", t0), CodeNameInvalid)
	mustCode(t, r.Join(2, "123456789012345678901", t0), CodeNameInvalid)
	mustCode(t, r.Join(2, "аня", t0), CodeNameTaken)
	mustOK(t, r.Join(2, "Борис", t0))
	mustOK(t, r.Join(2, "Борис", t0)) // repeated join is a no-op
	if len(r.Members) != 2 {
		t.Fatalf("duplicate member created")
	}
	mustCode(t, r.Rename(2, "АНЯ"), CodeNameTaken)
	mustOK(t, r.Rename(2, "Боря"))
	mustOK(t, r.Rename(2, "боря")) // own name in another case
}

func TestLobbyCapacityKickLeave(t *testing.T) {
	r, _ := NewRoom("ABC123", 1, "Owner", ModePlayer, DefaultSettings(5), t0)
	for i := int64(2); i <= 5; i++ {
		mustOK(t, r.Join(i, "P"+string(rune('a'+i)), t0))
	}
	mustCode(t, r.Join(6, "Extra", t0), CodeRoomFull)
	mustCode(t, r.Kick(2, 3), CodeNotOwner)
	mustCode(t, r.Kick(1, 1), CodeCannotKickSelf)
	mustOK(t, r.Kick(1, 3))
	if r.Member(3) != nil {
		t.Fatal("kicked member still present")
	}
	mustOK(t, r.Join(3, "Вернулся", t0)) // kicked player may rejoin
	mustOK(t, r.Leave(4))
	if len(r.Players()) != 4 {
		t.Fatalf("players = %d", len(r.Players()))
	}
	mustCode(t, r.Start(1, rand.New(rand.NewPCG(1, 1)), t0), CodeNotEnoughPlayers)
	mustOK(t, r.Leave(1))
	if r.Status != RoomClosed {
		t.Fatal("owner leaving must close the room")
	}
	mustCode(t, r.Join(9, "Поздний", t0), CodeRoomNotFound)
}

func TestHostModeDoesNotCountAsPlayer(t *testing.T) {
	r, _ := NewRoom("ABC123", 1, "Host", ModeHost, DefaultSettings(5), t0)
	for i := int64(2); i <= 6; i++ {
		mustOK(t, r.Join(i, "P"+string(rune('a'+i)), t0))
	}
	mustCode(t, r.Join(7, "Extra", t0), CodeRoomFull)
	for _, m := range r.Members {
		m.Connected = true
	}
	mustOK(t, r.Start(1, rand.New(rand.NewPCG(3, 4)), t0))
	if r.Member(1).Role != RoleNone {
		t.Fatal("host must not get a role")
	}
	counts := map[Role]int{}
	for _, p := range r.Players() {
		counts[p.Role]++
	}
	if counts[RoleMafia] != 1 || counts[RoleDoctor] != 1 || counts[RoleCivilian] != 3 {
		t.Fatalf("bad distribution: %v", counts)
	}
	mustCode(t, r.ConfirmRole(1, t0), CodeNotPlayer)
	mustCode(t, r.Join(8, "Late", t0), CodeGameStarted)
}

func TestStartRejectsInvalidRolesAndNonOwner(t *testing.T) {
	r, _ := NewRoom("ABC123", 1, "Owner", ModePlayer, DefaultSettings(12), t0)
	for i := int64(2); i <= 5; i++ {
		mustOK(t, r.Join(i, "P"+string(rune('a'+i)), t0))
	}
	r.Settings.MafiaCount = 3 // valid for 12 seats, invalid for 5 players
	mustCode(t, r.Start(2, rand.New(rand.NewPCG(1, 1)), t0), CodeNotOwner)
	mustCode(t, r.Start(1, rand.New(rand.NewPCG(1, 1)), t0), CodeInvalidRoles)
	if r.Status != RoomLobby || r.Game != nil {
		t.Fatal("failed start changed state")
	}
	mustOK(t, r.UpdateSettings(1, SettingsPatch{MafiaCount: ptr(1)}))
	mustOK(t, r.Start(1, rand.New(rand.NewPCG(1, 1)), t0))
	mustCode(t, r.UpdateSettings(1, SettingsPatch{MafiaCount: ptr(1)}), CodeWrongPhase)
}

func TestUpdateSettingsLimits(t *testing.T) {
	r, _ := NewRoom("ABC123", 1, "Owner", ModePlayer, DefaultSettings(8), t0)
	for i := int64(2); i <= 7; i++ {
		mustOK(t, r.Join(i, "P"+string(rune('a'+i)), t0))
	}
	mustCode(t, r.UpdateSettings(1, SettingsPatch{MaxPlayers: ptr(6)}), CodeInvalidSettings)
	mustCode(t, r.UpdateSettings(1, SettingsPatch{NightSeconds: ptr(5)}), CodeInvalidSettings)
	mustCode(t, r.UpdateSettings(2, SettingsPatch{NightSeconds: ptr(30)}), CodeNotOwner)
	mustOK(t, r.UpdateSettings(1, SettingsPatch{NightSeconds: ptr(30), RevealRoleOnDeath: ptr(true)}))
	if r.Settings.NightSeconds != 30 || !r.Settings.RevealRoleOnDeath {
		t.Fatal("settings not applied")
	}
	host := ModeHost
	mustOK(t, r.UpdateSettings(1, SettingsPatch{OwnerMode: &host}))
	if !r.Member(1).IsHost || len(r.Players()) != 6 {
		t.Fatal("owner mode not switched")
	}
}

// ---------------------------------------------------------------- night

func TestNightKill(t *testing.T) {
	r := std(t)
	mustOK(t, r.NightAction(1, 4, t0))
	mustOK(t, r.NightAction(2, 4, t0))
	mustOK(t, r.NightAction(3, 5, t0)) // last required action -> resolves
	if r.Game.Phase != PhaseDay {
		t.Fatalf("phase = %s", r.Game.Phase)
	}
	if r.Member(4).Alive {
		t.Fatal("target should be dead")
	}
	a := lastLog(r)
	if a.Type != "night_result" || a.EliminatedID == nil || *a.EliminatedID != 4 {
		t.Fatalf("bad announcement: %+v", a)
	}
	if a.RevealedRole != RoleNone {
		t.Fatal("role must not be revealed by default")
	}
}

func TestNightDoctorSaves(t *testing.T) {
	r := std(t)
	mustOK(t, r.NightAction(1, 4, t0))
	mustOK(t, r.NightAction(2, 4, t0))
	mustOK(t, r.NightAction(3, 4, t0))
	if !r.Member(4).Alive {
		t.Fatal("healed target must survive")
	}
	a := lastLog(r)
	if a.EliminatedID != nil || !a.Detail.Saved {
		t.Fatalf("bad announcement: %+v", a)
	}
	// Public view must not reveal the save.
	v, _ := r.ViewFor(3, t0)
	if v.Game.Log[len(v.Game.Log)-1].Detail != nil {
		t.Fatal("doctor must not see whether healing worked")
	}
}

func TestNightMafiaTieNoKill(t *testing.T) {
	r := std(t)
	mustOK(t, r.NightAction(1, 4, t0))
	mustOK(t, r.NightAction(2, 5, t0))
	mustOK(t, r.NightAction(3, 6, t0))
	for _, p := range r.Players() {
		if !p.Alive {
			t.Fatalf("player %d died on a mafia tie", p.UserID)
		}
	}
	if lastLog(r).Text != "Этой ночью никто не выбыл" {
		t.Fatalf("text = %q", lastLog(r).Text)
	}
}

func TestNightChangeChoiceAndTimer(t *testing.T) {
	r := std(t)
	mustOK(t, r.NightAction(1, 5, t0))
	mustOK(t, r.NightAction(1, 4, t0)) // change of mind: last choice counts
	mustOK(t, r.NightAction(2, 4, t0))
	if r.Game.Phase != PhaseNight {
		t.Fatal("night must wait for the doctor")
	}
	if r.Tick(t0.Add(59 * time.Second)) {
		t.Fatal("tick before deadline must not resolve")
	}
	if !r.Tick(t0.Add(60 * time.Second)) {
		t.Fatal("tick at deadline must resolve")
	}
	if r.Member(4).Alive || !r.Member(5).Alive {
		t.Fatal("wrong victim")
	}
	if r.Tick(t0.Add(61 * time.Second)) {
		t.Fatal("late tick must not resolve the next phase early")
	}
}

func TestNightInvalidActions(t *testing.T) {
	r := std(t)
	mustCode(t, r.NightAction(1, 2, t0), CodeInvalidTarget)  // mafia -> mafia
	mustCode(t, r.NightAction(4, 5, t0), CodeNoAction)       // civilian
	mustCode(t, r.NightAction(1, 99, t0), CodeInvalidTarget) // unknown
	mustCode(t, r.Vote(4, 5, t0), CodeWrongPhase)
	mustCode(t, r.NightAction(99, 4, t0), CodeNotMember)
	mustOK(t, r.NightAction(3, 3, t0)) // self-heal is allowed
	// Kill 4 and check the dead cannot act or be targeted.
	mustOK(t, r.NightAction(1, 4, t0))
	mustOK(t, r.NightAction(2, 4, t0))
	// all night actions are in: night resolved automatically
	r.advance(t0) // day -> vote
	mustCode(t, r.Vote(4, 5, t0), CodeNotAlive)
	mustCode(t, r.Vote(5, 4, t0), CodeInvalidTarget)
}

func TestDoctorRepeatHeal(t *testing.T) {
	r := newGame(t, RoleMafia, RoleDoctor, RoleCivilian, RoleCivilian, RoleCivilian, RoleCivilian, RoleMafia)
	// Night 1: doctor heals 3, mafia kills nobody (tie).
	mustOK(t, r.NightAction(2, 3, t0))
	mustOK(t, r.NightAction(1, 4, t0))
	mustOK(t, r.NightAction(7, 5, t0))
	r.advance(t0) // day -> vote
	r.advance(t0) // vote with no votes -> night 2
	if r.Game.Phase != PhaseNight || r.Game.Round != 2 {
		t.Fatalf("expected night 2, got %s %d", r.Game.Phase, r.Game.Round)
	}
	mustOK(t, r.NightAction(2, 3, t0)) // same target in consecutive nights
}

// ---------------------------------------------------------------- votes

func toVote(t *testing.T, r *Room) {
	t.Helper()
	mustOK(t, r.NightAction(1, 4, t0))
	mustOK(t, r.NightAction(2, 5, t0)) // tie -> no kill
	mustOK(t, r.NightAction(3, 6, t0))
	mustOK(t, r.EndPhase(1, t0)) // owner skips the discussion
	if r.Game.Phase != PhaseVote {
		t.Fatalf("phase = %s", r.Game.Phase)
	}
}

func TestVoteElimination(t *testing.T) {
	r := std(t)
	toVote(t, r)
	mustCode(t, r.Vote(4, 4, t0), CodeInvalidTarget) // self vote rejected
	votes := map[int64]int64{1: 4, 2: 4, 3: 1, 4: 1, 5: 1, 6: 1}
	for v, tg := range votes {
		mustOK(t, r.Vote(v, tg, t0))
	}
	if r.Member(1).Alive {
		t.Fatal("player 1 must be eliminated")
	}
	a := lastLog(r)
	if a.Type != "vote_result" || *a.EliminatedID != 1 || a.Tally[0].UserID != 1 || a.Tally[0].Votes != 4 {
		t.Fatalf("bad vote result: %+v", a)
	}
	if r.Game.Phase != PhaseNight || r.Game.Round != 2 {
		t.Fatalf("expected night 2, got %s", r.Game.Phase)
	}
}

func TestVoteHiddenUntilClosed(t *testing.T) {
	r := std(t)
	toVote(t, r)
	mustOK(t, r.Vote(4, 1, t0))
	v, _ := r.ViewFor(5, t0)
	if v.Game.Votes != nil {
		t.Fatal("other players' votes leaked")
	}
	if v.Me.Action.Selected != nil {
		t.Fatal("player 5 has not voted")
	}
	v4, _ := r.ViewFor(4, t0)
	if v4.Me.Action.Selected == nil || *v4.Me.Action.Selected != 1 {
		t.Fatal("own vote must be visible")
	}
}

func TestRevoteThenElimination(t *testing.T) {
	r := std(t)
	toVote(t, r)
	for v, tg := range map[int64]int64{1: 4, 2: 4, 3: 4, 4: 5, 5: 6, 6: 5} {
		mustOK(t, r.Vote(v, tg, t0))
	}
	// 4 has 3 votes, 5 has 2: unique leader.
	if r.Member(4).Alive {
		t.Fatal("4 must be out")
	}
	r2 := std(t)
	toVote(t, r2)
	for v, tg := range map[int64]int64{1: 4, 2: 4, 3: 5, 4: 5, 5: 6, 6: 1} {
		mustOK(t, r2.Vote(v, tg, t0))
	}
	if r2.Game.Phase != PhaseRevote {
		t.Fatalf("expected revote, got %s", r2.Game.Phase)
	}
	if got := r2.Game.RevoteCandidates; len(got) != 2 || got[0] != 4 || got[1] != 5 {
		t.Fatalf("candidates = %v", got)
	}
	mustCode(t, r2.Vote(1, 6, t0), CodeInvalidTarget) // not a candidate
	for v, tg := range map[int64]int64{1: 4, 2: 4, 3: 4, 4: 5, 5: 4, 6: 4} {
		mustOK(t, r2.Vote(v, tg, t0))
	}
	if r2.Member(4).Alive {
		t.Fatal("4 must be eliminated in the revote")
	}
	if r2.Game.Phase != PhaseNight {
		t.Fatalf("phase = %s", r2.Game.Phase)
	}
}

func TestRevoteTieNoElimination(t *testing.T) {
	r := std(t)
	toVote(t, r)
	for v, tg := range map[int64]int64{1: 4, 2: 4, 3: 5, 4: 5, 5: 6, 6: 1} {
		mustOK(t, r.Vote(v, tg, t0))
	}
	for v, tg := range map[int64]int64{1: 4, 2: 4, 3: 5, 4: 5, 5: 4, 6: 5} {
		mustOK(t, r.Vote(v, tg, t0))
	}
	for _, p := range r.Players() {
		if !p.Alive {
			t.Fatalf("nobody must be eliminated, %d is out", p.UserID)
		}
	}
	if lastLog(r).Text != "Повторное голосование закончилось ничьей — никто не выбыл" {
		t.Fatalf("text = %q", lastLog(r).Text)
	}
	if r.Game.Phase != PhaseNight || r.Game.Round != 2 {
		t.Fatalf("phase = %s round %d", r.Game.Phase, r.Game.Round)
	}
}

func TestVoteNoVotesByTimer(t *testing.T) {
	r := std(t)
	toVote(t, r)
	mustOK(t, r.Vote(4, 1, t0))
	if !r.Tick(t0.Add(60 * time.Second)) {
		t.Fatal("vote must close by timer")
	}
	if r.Member(1).Alive {
		t.Fatal("single vote is a unique maximum")
	}
}

// ---------------------------------------------------------------- win

func TestTownWins(t *testing.T) {
	r := newGame(t, RoleMafia, RoleDoctor, RoleCivilian, RoleCivilian, RoleCivilian)
	mustOK(t, r.NightAction(1, 3, t0))
	mustOK(t, r.NightAction(2, 3, t0)) // saved
	mustOK(t, r.EndPhase(1, t0))
	for v, tg := range map[int64]int64{1: 2, 2: 1, 3: 1, 4: 1, 5: 1} {
		mustOK(t, r.Vote(v, tg, t0))
	}
	if r.Game.Status != GameFinished || r.Game.Winner != SideTown || r.Status != RoomFinished {
		t.Fatalf("expected town win, got %s/%s", r.Game.Status, r.Game.Winner)
	}
	if _, ok := r.NextDeadline(); ok {
		t.Fatal("finished game must not have timers")
	}
	mustCode(t, r.Vote(2, 3, t0), CodeGameNotActive)
	// Results and roles are visible to everyone after the game.
	v, _ := r.ViewFor(3, t0)
	if v.Me.Result != "win" {
		t.Fatalf("result = %s", v.Me.Result)
	}
	for _, p := range v.Players {
		if p.Role == RoleNone {
			t.Fatal("all roles must be revealed after the game")
		}
	}
	v1, _ := r.ViewFor(1, t0)
	if v1.Me.Result != "lose" {
		t.Fatalf("mafia result = %s", v1.Me.Result)
	}
	h := r.HistoryRecords()
	if len(h) != 5 || h[0].Winner != SideTown || h[0].Status != GameFinished || len(h[0].Roster) != 5 {
		t.Fatalf("bad history: %+v", h)
	}
}

func TestMafiaWinsByParity(t *testing.T) {
	// 2 mafia vs 3 others: one night kill gives 2 vs 2 -> mafia wins.
	r := newGame(t, RoleMafia, RoleMafia, RoleDoctor, RoleCivilian, RoleCivilian)
	mustOK(t, r.NightAction(1, 4, t0))
	mustOK(t, r.NightAction(2, 4, t0))
	mustOK(t, r.NightAction(3, 5, t0))
	if r.Game.Status != GameFinished || r.Game.Winner != SideMafia {
		t.Fatalf("expected mafia win, got %s/%s", r.Game.Status, r.Game.Winner)
	}
	if lastLog(r).Type != "game_over" {
		t.Fatal("missing game_over announcement")
	}
}

func TestFinishRequiresConfirmation(t *testing.T) {
	r := std(t)
	mustCode(t, r.Finish(2, true, t0), CodeNotOwner)
	mustCode(t, r.Finish(1, false, t0), CodeConfirmRequired)
	if r.Game.Status != GameActive {
		t.Fatal("unconfirmed finish changed state")
	}
	mustOK(t, r.Finish(1, true, t0.Add(time.Minute)))
	if r.Game.Status != GameAborted || r.Status != RoomFinished {
		t.Fatal("game must be aborted")
	}
	h := r.HistoryRecords()
	if h[0].Result != "aborted" || h[0].DurationSeconds != 60 {
		t.Fatalf("bad history: %+v", h[0])
	}
}

// ---------------------------------------------------------------- visibility

func TestVisibility(t *testing.T) {
	r := std(t)
	roleOf := func(v View, uid int64) Role {
		for _, p := range v.Players {
			if p.UserID == uid {
				return p.Role
			}
		}
		return "?"
	}
	civ, _ := r.ViewFor(4, t0)
	for uid := int64(1); uid <= 6; uid++ {
		if uid != 4 && roleOf(civ, uid) != RoleNone {
			t.Fatalf("civilian sees role of %d", uid)
		}
	}
	if roleOf(civ, 4) != RoleCivilian || civ.Me.RoleDescription == "" {
		t.Fatal("civilian must see own role and description")
	}
	doc, _ := r.ViewFor(3, t0)
	if roleOf(doc, 1) != RoleNone || doc.Game.MafiaTargets != nil {
		t.Fatal("doctor sees hidden data")
	}
	maf, _ := r.ViewFor(1, t0)
	if roleOf(maf, 2) != RoleMafia || roleOf(maf, 3) != RoleNone {
		t.Fatal("mafia must see allies only")
	}
	mustOK(t, r.NightAction(2, 5, t0))
	maf, _ = r.ViewFor(1, t0)
	if maf.Game.MafiaTargets[2] != 5 {
		t.Fatal("mafia should see allies' choices")
	}
	if maf.Me.Action == nil || maf.Me.Action.Type != "night_kill" || containsID(maf.Me.Action.Targets, 2) {
		t.Fatalf("bad mafia action: %+v", maf.Me.Action)
	}
	civ, _ = r.ViewFor(4, t0)
	if civ.Game.MafiaTargets != nil || civ.Game.ActedCount != 0 {
		t.Fatal("night actions leaked to civilian")
	}
}

func TestHostSeesEverything(t *testing.T) {
	r, _ := NewRoom("ABC123", 1, "Host", ModeHost, DefaultSettings(6), t0)
	for i := int64(2); i <= 7; i++ {
		mustOK(t, r.Join(i, "P"+string(rune('a'+i)), t0))
	}
	for _, m := range r.Members {
		m.Connected = true
	}
	mustOK(t, r.Start(1, rand.New(rand.NewPCG(9, 9)), t0))
	mustCode(t, r.EndPhase(2, t0), CodeNotOwner)
	mustOK(t, r.EndPhase(1, t0)) // host skips role reveal
	v, _ := r.ViewFor(1, t0)
	for _, p := range v.Players {
		if !p.IsHost && p.Role == RoleNone {
			t.Fatal("host must see all roles")
		}
	}
	if v.Me.Action != nil {
		t.Fatal("host has no game actions")
	}
	var mafia, victim int64
	for _, p := range r.Players() {
		if p.Role == RoleMafia {
			mafia = p.UserID
		}
	}
	for _, p := range r.Players() {
		if p.Role == RoleCivilian {
			victim = p.UserID
			break
		}
	}
	mustOK(t, r.NightAction(mafia, victim, t0))
	v, _ = r.ViewFor(1, t0)
	if v.Game.MafiaTargets[mafia] != victim {
		t.Fatal("host must see submitted actions")
	}
	mustOK(t, r.EndPhase(1, t0))
	v, _ = r.ViewFor(1, t0)
	if v.Game.Log[0].Detail == nil {
		t.Fatal("host must see phase details")
	}
}

func TestRevealOnDeath(t *testing.T) {
	r := std(t)
	r.Settings.RevealRoleOnDeath = true
	mustOK(t, r.NightAction(1, 3, t0))
	mustOK(t, r.NightAction(2, 3, t0))
	mustOK(t, r.NightAction(3, 4, t0))
	if lastLog(r).RevealedRole != RoleDoctor {
		t.Fatal("role must be revealed")
	}
	v, _ := r.ViewFor(5, t0)
	for _, p := range v.Players {
		if p.UserID == 3 && p.Role != RoleDoctor {
			t.Fatal("dead player's role must be public")
		}
		if p.UserID == 1 && p.Role != RoleNone {
			t.Fatal("living roles must stay hidden")
		}
	}
	// The dead doctor does not gain access to other roles.
	dv, _ := r.ViewFor(3, t0)
	for _, p := range dv.Players {
		if p.UserID == 1 && p.Role != RoleNone {
			t.Fatal("elimination must not widen access")
		}
	}
}

// ---------------------------------------------------------------- pause / connection

func TestPauseFreezesTimer(t *testing.T) {
	r := std(t)
	mustCode(t, r.Pause(2, t0), CodeNotOwner)
	mustOK(t, r.Pause(1, t0.Add(20*time.Second)))
	mustCode(t, r.NightAction(1, 4, t0), CodeGamePaused)
	if r.Tick(t0.Add(10 * time.Minute)) {
		t.Fatal("paused game must not advance")
	}
	mustOK(t, r.Resume(1, t0.Add(10*time.Minute)))
	d, ok := r.NextDeadline()
	if !ok || !d.Equal(t0.Add(10*time.Minute+40*time.Second)) {
		t.Fatalf("deadline = %v", d)
	}
}

func TestPlayerDisconnectPausesAndOwnerContinues(t *testing.T) {
	r := std(t)
	r.SetConnected(5, false, t0)
	if !r.Game.Paused || r.Game.PauseReason != PausePlayerDisconnected {
		t.Fatalf("expected auto pause, got %v %s", r.Game.Paused, r.Game.PauseReason)
	}
	mustOK(t, r.Resume(1, t0)) // continue without player 5
	if r.Game.Paused {
		t.Fatal("owner continued the game")
	}
	// Player 5 is a civilian; night resolves when mafia and doctor act.
	mustOK(t, r.NightAction(1, 4, t0))
	mustOK(t, r.NightAction(2, 4, t0))
	mustOK(t, r.NightAction(3, 6, t0))
	if r.Game.Phase != PhaseDay {
		t.Fatal("night must resolve")
	}
	r.SetConnected(5, true, t0)
	if r.Member(5).Role != RoleCivilian || !r.Member(5).Alive {
		t.Fatal("reconnected player keeps role and seat")
	}
	r.SetConnected(5, false, t0)
	if !r.Game.Paused {
		t.Fatal("a fresh disconnect pauses again")
	}
	r.SetConnected(5, true, t0)
	if r.Game.Paused {
		t.Fatal("auto pause lifts when the player returns")
	}
}

func TestOwnerDisconnectPausesUntilReturn(t *testing.T) {
	r := std(t)
	r.SetConnected(1, false, t0.Add(10*time.Second))
	if !r.Game.Paused || r.Game.PauseReason != PauseOwnerDisconnected {
		t.Fatal("owner disconnect must pause")
	}
	if r.Tick(t0.Add(time.Hour)) {
		t.Fatal("no progress without the owner")
	}
	r.SetConnected(1, true, t0.Add(time.Hour))
	if r.Game.Paused {
		t.Fatal("game resumes when the owner returns")
	}
	d, _ := r.NextDeadline()
	if !d.Equal(t0.Add(time.Hour + 50*time.Second)) {
		t.Fatalf("deadline = %v", d)
	}
}

func TestRoleRevealWaitsForConfirmations(t *testing.T) {
	r, _ := NewRoom("ABC123", 1, "Owner", ModePlayer, DefaultSettings(5), t0)
	for i := int64(2); i <= 5; i++ {
		mustOK(t, r.Join(i, "P"+string(rune('a'+i)), t0))
	}
	for _, m := range r.Members {
		m.Connected = true
	}
	mustOK(t, r.Start(1, rand.New(rand.NewPCG(5, 5)), t0))
	for i := int64(1); i <= 4; i++ {
		mustOK(t, r.ConfirmRole(i, t0))
	}
	if r.Game.Phase != PhaseRoleReveal {
		t.Fatal("night must wait for every confirmation")
	}
	if r.Tick(t0.Add(time.Hour)) {
		t.Fatal("role reveal has no timer")
	}
	mustOK(t, r.ConfirmRole(5, t0))
	if r.Game.Phase != PhaseNight {
		t.Fatal("night must start after all confirmations")
	}
}

func TestLeaders(t *testing.T) {
	l, m := Leaders(map[int64]int{3: 2, 1: 2, 2: 1})
	if m != 2 || len(l) != 2 || l[0] != 1 || l[1] != 3 {
		t.Fatalf("leaders = %v %d", l, m)
	}
	if _, ok := ResolveMafiaTarget(map[int64]int64{}); ok {
		t.Fatal("no votes means no kill")
	}
	if id, ok := ResolveMafiaTarget(map[int64]int64{1: 5, 2: 5, 3: 6}); !ok || id != 5 {
		t.Fatal("majority target expected")
	}
}

func TestStartDistributionRandomAndComplete(t *testing.T) {
	seen := map[int64]bool{}
	for seed := uint64(0); seed < 30; seed++ {
		r, _ := NewRoom("ABC123", 1, "Owner", ModePlayer, DefaultSettings(8), t0)
		for i := int64(2); i <= 8; i++ {
			mustOK(t, r.Join(i, "P"+string(rune('a'+i)), t0))
		}
		mustOK(t, r.Start(1, rand.New(rand.NewPCG(seed, seed+1)), t0))
		counts := map[Role]int{}
		for _, p := range r.Players() {
			counts[p.Role]++
			if p.Role == RoleMafia {
				seen[p.UserID] = true
			}
		}
		if counts[RoleMafia] != 2 || counts[RoleDoctor] != 1 || counts[RoleCivilian] != 5 {
			t.Fatalf("bad distribution %v", counts)
		}
	}
	if len(seen) < 6 {
		t.Fatalf("distribution does not look random: %v", seen)
	}
}
