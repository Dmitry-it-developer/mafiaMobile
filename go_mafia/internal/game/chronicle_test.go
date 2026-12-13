package game

import "testing"

func awardOf(c *Chronicle, code string) *Award {
	for i := range c.Awards {
		if c.Awards[i].Code == code {
			return &c.Awards[i]
		}
	}
	return nil
}

// Players 1,2 mafia; 3 doctor; 4,5,6 civilians.
func TestChronicleAwardsAndSuspicions(t *testing.T) {
	r := std(t)
	if r.Chronicle() != nil {
		t.Fatal("no chronicle while the game runs")
	}
	mustCode(t, r.Suspect(4, 1), CodeWrongPhase) // night

	// Night 1: the doctor saves player 4.
	mustOK(t, r.NightAction(1, 4, t0))
	mustOK(t, r.NightAction(2, 4, t0))
	mustOK(t, r.NightAction(3, 4, t0))

	// Day 1: suspicions are public and live only during the day.
	mustOK(t, r.Suspect(4, 1))
	mustOK(t, r.Suspect(5, 1))
	mustOK(t, r.Suspect(1, 4))
	mustOK(t, r.Suspect(5, 2)) // changed mind
	if err := r.Suspect(5, 2); err != ErrNoChange {
		t.Fatalf("repeated suspicion must be a no-op, got %v", err)
	}
	if err := r.Suspect(6, 0); err != ErrNoChange {
		t.Fatalf("withdrawing nothing must be a no-op, got %v", err)
	}
	mustCode(t, r.Suspect(6, 6), CodeInvalidTarget)
	v, _ := r.ViewFor(6, t0)
	if len(v.Game.Suspicions) != 3 {
		t.Fatalf("suspicions: %+v", v.Game.Suspicions)
	}
	mustOK(t, r.Suspect(1, 0)) // withdraw
	v, _ = r.ViewFor(6, t0)
	if len(v.Game.Suspicions) != 2 || v.Game.Chronicle != nil {
		t.Fatalf("suspicions after withdraw: %+v", v.Game.Suspicions)
	}

	mustOK(t, r.EndPhase(1, t0))
	mustCode(t, r.Suspect(6, 1), CodeWrongPhase) // not while voting (FR-VOTE-06)
	for voter, target := range map[int64]int64{1: 4, 2: 1, 3: 1, 4: 1, 5: 1, 6: 1} {
		mustOK(t, r.Vote(voter, target, t0))
	}
	if r.Member(1).Alive {
		t.Fatal("player 1 must be voted out")
	}
	if len(r.Game.Suspicions) != 0 {
		t.Fatal("suspicions must be cleared at night")
	}
	mustCode(t, r.Suspect(4, 2), CodeWrongPhase)

	// Night 2: player 5 dies (first blood).
	mustOK(t, r.NightAction(2, 5, t0))
	mustOK(t, r.NightAction(3, 6, t0))
	mustOK(t, r.EndPhase(1, t0))
	for voter, target := range map[int64]int64{2: 4, 3: 2, 4: 2, 6: 2} {
		mustOK(t, r.Vote(voter, target, t0))
	}
	if r.Game.Status != GameFinished || r.Game.Winner != SideTown {
		t.Fatalf("expected town win: %s/%s", r.Game.Status, r.Game.Winner)
	}

	c := r.Chronicle()
	if c == nil || len(c.Entries) != 5 { // night, vote, night, vote, end
		t.Fatalf("entries: %+v", c)
	}
	if c.Entries[0].Kind != "night" || c.Entries[0].EliminatedID != nil || c.Entries[4].Kind != "end" {
		t.Fatalf("entry kinds: %+v", c.Entries)
	}
	want := map[string]int64{
		"guardian_angel": 3, // saved player 4
		"sherlock":       3, // 3, 4 and 6 hit the mafia twice; lowest id wins
		"lightning_rod":  1, // 5 votes against
		"family_traitor": 2, // mafia 2 voted against ally 1
		"first_blood":    5,
	}
	for code, uid := range want {
		a := awardOf(c, code)
		if a == nil || a.UserID != uid || a.Name == "" || a.Reason == "" {
			t.Errorf("award %s: %+v", code, a)
		}
	}
	if awardOf(c, "shadow") != nil {
		t.Error("no surviving mafia, no shadow")
	}
	v, _ = r.ViewFor(4, t0)
	if v.Game.Chronicle == nil || len(v.Game.Chronicle.Awards) != len(c.Awards) {
		t.Fatal("finished game view must carry the chronicle")
	}
	if h := r.HistoryRecords(); h[0].Chronicle == nil {
		t.Fatal("history must carry the chronicle")
	}
}

func TestChronicleShadowAndNoLeakDuringPlay(t *testing.T) {
	// 2 mafia vs 3 others: one kill ends it, mafia 1 never got a vote.
	r := newGame(t, RoleMafia, RoleMafia, RoleDoctor, RoleCivilian, RoleCivilian)
	v, _ := r.ViewFor(4, t0)
	if v.Game.Chronicle != nil {
		t.Fatal("chronicle leaked during play")
	}
	mustOK(t, r.NightAction(1, 4, t0))
	mustOK(t, r.NightAction(2, 4, t0))
	mustOK(t, r.NightAction(3, 5, t0))
	c := r.Chronicle()
	if a := awardOf(c, "shadow"); a == nil || a.UserID != 1 {
		t.Fatalf("shadow: %+v", c.Awards)
	}
	if c.Entries[0].EliminatedID == nil || *c.Entries[0].EliminatedID != 4 {
		t.Fatalf("night entry: %+v", c.Entries[0])
	}
}

func TestRecommend(t *testing.T) {
	b := Recommend(7, nil)
	if b.Source != "heuristic" || b.Recommended.Mafia != 2 || b.Recommended.Doctors != 1 {
		t.Fatalf("heuristic: %+v", b.Recommended)
	}
	for n := MinPlayers; n <= MaxPlayers; n++ {
		r := Recommend(n, nil).Recommended
		if ValidateComposition(r.Mafia, r.Doctors, n) != nil || r.Civilians != n-r.Mafia-r.Doctors {
			t.Errorf("%d players: invalid recommendation %+v", n, r)
		}
	}
	stats := []CompositionStat{
		{Players: 7, Mafia: 2, Doctors: 1, Games: 10, MafiaWins: 9},
		{Players: 7, Mafia: 1, Doctors: 1, Games: 10, MafiaWins: 5},
		{Players: 7, Mafia: 2, Doctors: 2, Games: 2, MafiaWins: 1}, // too few
		{Players: 8, Mafia: 3, Doctors: 1, Games: 50, MafiaWins: 25},
	}
	b = Recommend(7, stats)
	if b.Source != "statistics" || b.Recommended.Mafia != 1 || b.Recommended.Verdict != "balanced" {
		t.Fatalf("statistics: %+v", b.Recommended)
	}
	for _, o := range b.Options {
		switch {
		case o.Mafia == 2 && o.Doctors == 1 && o.Verdict != "mafia_favored":
			t.Errorf("2/1 verdict %s", o.Verdict)
		case o.Mafia == 2 && o.Doctors == 2 && (o.Verdict != "not_enough_data" || o.MafiaWinRate != nil):
			t.Errorf("2/2 must lack data: %+v", o)
		}
	}
}
