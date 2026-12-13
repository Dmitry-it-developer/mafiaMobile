package bot_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gomafia/server/internal/auth"
	"github.com/gomafia/server/internal/bot"
	"github.com/gomafia/server/internal/game"
	"github.com/gomafia/server/internal/httpapi"
	"github.com/gomafia/server/internal/hub"
	"github.com/gomafia/server/internal/store"
)

func server(t *testing.T) string {
	st := store.NewMemory()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := hub.New(st, hub.DefaultConfig(), log)
	srv := httptest.NewServer(httpapi.New(st, h, auth.NewTokens("bot-test-secret-bot-test-secret-xx", time.Hour), log, httpapi.Options{GuestPerMinute: 1000}).Handler())
	t.Cleanup(func() { h.Shutdown(); srv.Close() })
	return srv.URL
}

// playBots runs one full game with n bots (bot 0 owns the room).
func playBots(t *testing.T, url string, n int, settings map[string]any) []game.View {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	bots := make([]*bot.Bot, n)
	for i := range bots {
		cfg := bot.Config{Server: url, Name: fmt.Sprintf("Бот %d", i+1), MinDelay: 5 * time.Millisecond, MaxDelay: 40 * time.Millisecond}
		if i == 0 {
			cfg.StartWhen, cfg.FastDay, cfg.AutoResume = n, true, true
		}
		bots[i] = bot.New(cfg)
		if err := bots[i].Guest(ctx); err != nil {
			t.Fatal(err)
		}
	}
	v, err := bots[0].CreateRoom(ctx, map[string]any{"max_players": n, "settings": settings})
	if err != nil {
		t.Fatal(err)
	}
	code := v.Room.Code
	for _, b := range bots[1:] {
		if err := b.Join(ctx, code); err != nil {
			t.Fatal(err)
		}
	}
	finals := make([]game.View, n)
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i, b := range bots {
		wg.Add(1)
		go func(i int, b *bot.Bot) {
			defer wg.Done()
			fv, err := b.Play(ctx, code)
			if err != nil {
				errs <- fmt.Errorf("bot %d: %w", i, err)
			}
			finals[i] = fv
		}(i, b)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	return finals
}

func TestBotsPlayFullGames(t *testing.T) {
	url := server(t)
	wins := map[game.Side]int{}
	configs := []struct {
		n        int
		settings map[string]any
	}{
		{5, map[string]any{"mafia_count": 1}},
		{7, map[string]any{"mafia_count": 2}},
		{12, map[string]any{"mafia_count": 3, "doctor_count": 2}},
		{6, map[string]any{"mafia_count": 2, "reveal_role_on_death": true}},
		{9, map[string]any{"mafia_count": 2, "doctor_count": 2}},
	}
	for round := 0; round < 2; round++ {
		for _, c := range configs {
			finals := playBots(t, url, c.n, c.settings)
			ref := finals[0]
			if ref.Game == nil || ref.Game.Status != game.GameFinished || ref.Game.Winner == game.SideNone {
				t.Fatalf("game did not finish: %+v", ref.Game)
			}
			wins[ref.Game.Winner]++
			for i, v := range finals {
				if v.Game.Winner != ref.Game.Winner || len(v.Game.Log) != len(ref.Game.Log) {
					t.Fatalf("bot %d diverged from the reference state", i)
				}
				if v.Me.Result != "win" && v.Me.Result != "lose" {
					t.Fatalf("bot %d result %q", i, v.Me.Result)
				}
			}
		}
	}
	t.Logf("10 bot games: town %d, mafia %d", wins[game.SideTown], wins[game.SideMafia])
}
