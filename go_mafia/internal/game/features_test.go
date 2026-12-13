package game

import (
	"strings"
	"testing"
	"time"
)

func TestRematchKeepsCompany(t *testing.T) {
	r := newGame(t, RoleMafia, RoleDoctor, RoleCivilian, RoleCivilian, RoleCivilian)
	mustCode(t, r.Rematch(1, nil, nil), CodeWrongPhase) // game still running
	mustOK(t, r.Finish(1, true, t0))
	mustCode(t, r.Rematch(2, nil, nil), CodeNotOwner)
	mustCode(t, r.Rematch(1, nil, map[int64]bool{1: true}), CodeAlreadyInRoom)
	online := map[int64]bool{1: true, 2: true, 3: true}
	mustOK(t, r.Rematch(1, online, map[int64]bool{5: true}))
	if r.Status != RoomLobby || r.Game != nil || len(r.Members) != 4 {
		t.Fatalf("rematch: status %s, members %d", r.Status, len(r.Members))
	}
	for _, m := range r.Members {
		if m.Role != RoleNone || m.Alive || m.RoleConfirmed || m.EliminatedCause != "" {
			t.Fatalf("member %d not reset: %+v", m.UserID, m)
		}
		if m.Connected != online[m.UserID] {
			t.Fatalf("connection flag of %d not refreshed", m.UserID)
		}
	}
	mustOK(t, r.Join(5, "Вернулся", t0)) // a new seat is free again
}

func TestNarrationDoesNotLeakSaves(t *testing.T) {
	// Night with a doctor save vs. night with a mafia tie: same public story.
	saved := std(t)
	mustOK(t, saved.NightAction(1, 4, t0))
	mustOK(t, saved.NightAction(2, 4, t0))
	mustOK(t, saved.NightAction(3, 4, t0))
	tie := std(t)
	mustOK(t, tie.NightAction(1, 4, t0))
	mustOK(t, tie.NightAction(2, 5, t0))
	mustOK(t, tie.NightAction(3, 6, t0))
	if saved.Narration() != tie.Narration() {
		t.Fatalf("narration differs:\n%s\n%s", saved.Narration(), tie.Narration())
	}
	if !strings.HasPrefix(saved.Narration(), "Город просыпается.") {
		t.Fatalf("narration = %q", saved.Narration())
	}
	killed := std(t)
	mustOK(t, killed.NightAction(1, 4, t0))
	mustOK(t, killed.NightAction(2, 4, t0))
	mustOK(t, killed.NightAction(3, 5, t0))
	if !strings.Contains(killed.Narration(), killed.Member(4).Name) {
		t.Fatalf("victim missing in %q", killed.Narration())
	}
	v, _ := killed.ViewFor(5, t0)
	if v.Game.Narration == "" {
		t.Fatal("narration must be in the view")
	}
	killed.advance(t0) // -> vote
	if killed.Narration() == "" {
		t.Fatal("vote narration")
	}
}

func TestErrorFields(t *testing.T) {
	if e := ValidateComposition(3, 1, 5); e == nil || e.Field != "mafia_count" {
		t.Fatalf("mafia field: %+v", e)
	}
	if e := ValidateComposition(1, 4, 5); e == nil || e.Field != "doctor_count" {
		t.Fatalf("doctor field: %+v", e)
	}
	s := DefaultSettings(8)
	s.RevoteSeconds = 1
	if e := s.Validate(); e == nil || e.Field != "revote_seconds" {
		t.Fatalf("timer field: %+v", e)
	}
	if _, e := NormalizeName("x"); e == nil || e.Field != "name" {
		t.Fatalf("name field: %+v", e)
	}
	if ErrNotOwner.Field != "" || ErrNameTaken.Field != "name" {
		t.Fatal("shared errors must not be mutated by withField")
	}
}

func TestComputeStats(t *testing.T) {
	at := func(m int) time.Time { return t0.Add(time.Duration(m) * time.Minute) }
	recs := []HistoryRecord{
		{UserID: 7, Role: RoleMafia, Result: "win", Status: GameFinished, EndedAt: at(1), DurationSeconds: 600,
			Roster: []RosterEntry{{UserID: 7, Alive: true}}},
		{UserID: 7, Role: RoleMafia, Result: "win", Status: GameFinished, EndedAt: at(2), DurationSeconds: 600},
		{UserID: 7, Role: RoleDoctor, Result: "lose", Status: GameFinished, EndedAt: at(3), DurationSeconds: 300},
		{UserID: 7, Role: RoleCivilian, Result: "aborted", Status: GameAborted, EndedAt: at(4), DurationSeconds: 60},
		{UserID: 7, Role: RoleCivilian, Result: "win", Status: GameFinished, EndedAt: at(5), DurationSeconds: 100},
		{UserID: 7, Result: "host", Status: GameFinished, EndedAt: at(6), DurationSeconds: 100},
	}
	s := ComputeStats(7, recs)
	if s.GamesPlayed != 5 || s.GamesHosted != 1 || s.Finished != 4 || s.Aborted != 1 || s.Wins != 3 || s.Losses != 1 {
		t.Fatalf("counts: %+v", s)
	}
	if s.WinRate != 0.75 || s.BestStreak != 2 || s.CurrentStreak != 1 || s.Survived != 1 {
		t.Fatalf("rates: %+v", s)
	}
	if s.ByRole[RoleMafia].Wins != 2 || s.FavoriteRole != RoleMafia || s.TotalPlaySeconds != 1760 {
		t.Fatalf("roles: %+v", s)
	}
	if s.Title != "Завсегдатай" || ComputeStats(7, nil).Title != "Новичок в городе" {
		t.Fatalf("title: %s", s.Title)
	}
}

func TestResumeManualPauseRechecksDisconnects(t *testing.T) {
	r := std(t)
	mustOK(t, r.Pause(1, t0))
	r.SetConnected(5, false, t0) // drops during the break
	if r.Game.PauseReason != PauseManual {
		t.Fatal("manual pause keeps its reason")
	}
	mustOK(t, r.Resume(1, t0))
	if !r.Game.Paused || r.Game.PauseReason != PausePlayerDisconnected {
		t.Fatalf("expected disconnect pause, got %v %s", r.Game.Paused, r.Game.PauseReason)
	}
	if r.Game.IgnoreDisconnected[5] {
		t.Fatal("must not silently continue without the player")
	}
	mustOK(t, r.Resume(1, t0)) // explicit "continue without"
	if r.Game.Paused || !r.Game.IgnoreDisconnected[5] {
		t.Fatal("owner explicitly continued")
	}
}

func TestOwnerGoneAndAbandon(t *testing.T) {
	r := std(t)
	if _, waiting := r.OwnerGoneFor(t0); waiting {
		t.Fatal("owner is here")
	}
	r.SetConnected(5, false, t0) // player pause first
	r.SetConnected(1, false, t0.Add(time.Minute))
	if got, _ := r.OwnerGoneFor(t0.Add(11 * time.Minute)); got != 10*time.Minute {
		t.Fatalf("gone for %v (must count from the owner's disconnect)", got)
	}
	mustOK(t, r.Abandon(t0.Add(11*time.Minute)))
	if r.Game.Status != GameAborted || r.Status != RoomFinished || len(r.HistoryRecords()) != 6 {
		t.Fatal("abandoned game must be aborted with history")
	}
	r2 := std(t)
	mustCode(t, r2.Abandon(t0), CodeWrongPhase)
}
