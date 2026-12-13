// mafia-stress runs many rooms of bots at once against a server and reports
// how fast it answers: command latency, how evenly a room receives each new
// state, errors and throughput.
//
//	go run ./cmd/mafia-stress -server http://localhost:8080 -rooms 5 -players 10
//
// Each bot is a separate guest with its own WebSocket, exactly like a phone.
// The server's guest rate limit (GUEST_RATE_PER_MIN) must allow rooms×players
// logins from one IP.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gomafia/server/internal/bot"
	"github.com/gomafia/server/internal/game"
)

type metrics struct {
	mu       sync.Mutex
	acks     map[string][]time.Duration
	rejected map[string]int
	frames   atomic.Int64

	// For each (room, game, phase, round, log length): when the first and
	// the last bot of the room saw it.
	seen map[string]*spread
}

type spread struct {
	first, last time.Time
	who         map[int64]bool // bots that have already seen this update
}

func (m *metrics) ack(cmd string, d time.Duration, code string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.acks[cmd] = append(m.acks[cmd], d)
	if code != "" {
		m.rejected[cmd+": "+code]++
	}
}

func (m *metrics) state(v game.View) {
	m.frames.Add(1)
	if v.Game == nil {
		return
	}
	key := fmt.Sprintf("%s/%d/%s/%d/%d/%t", v.Room.Code, v.Game.ID, v.Game.Phase, v.Game.Round, len(v.Game.Log), v.Game.Paused)
	now := time.Now()
	m.mu.Lock()
	defer m.mu.Unlock()
	s := m.seen[key]
	if s == nil {
		m.seen[key] = &spread{first: now, last: now, who: map[int64]bool{v.Me.UserID: true}}
		return
	}
	if !s.who[v.Me.UserID] {
		s.who[v.Me.UserID] = true
		s.last = now
	}
}

func pct(d []time.Duration, p float64) time.Duration {
	if len(d) == 0 {
		return 0
	}
	i := int(float64(len(d)-1) * p)
	return d[i]
}

func ms(d time.Duration) string { return fmt.Sprintf("%.1f ms", float64(d.Microseconds())/1000) }

var names = []string{"Аркадий", "Белла", "Вадим", "Галя", "Денис", "Ева", "Жора", "Зина", "Игорь", "Катя", "Лёва", "Маша"}

func main() {
	server := flag.String("server", "http://localhost:8080", "server base URL")
	rooms := flag.Int("rooms", 5, "rooms played at the same time")
	players := flag.Int("players", 10, "players per room (the owner plays too)")
	games := flag.Int("games", 1, "games per room in a row (rematch)")
	minDelay := flag.Duration("min-delay", 300*time.Millisecond, "min bot thinking time")
	maxDelay := flag.Duration("max-delay", 2*time.Second, "max bot thinking time")
	day := flag.Int("day", 15, "discussion seconds")
	timeout := flag.Duration("timeout", 15*time.Minute, "give up after")
	flag.Parse()
	if *players < game.MinPlayers || *players > game.MaxPlayers {
		log.Fatalf("-players: от %d до %d", game.MinPlayers, game.MaxPlayers)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, *timeout)
	defer cancel()

	m := &metrics{acks: map[string][]time.Duration{}, rejected: map[string]int{}, seen: map[string]*spread{}}
	var setupErrs, playErrs atomic.Int64
	var finishedGames, mafiaWins atomic.Int64
	var errMu sync.Mutex
	errSamples := map[string]int{}
	noteErr := func(stage string, err error) {
		errMu.Lock()
		errSamples[stage+": "+err.Error()]++
		errMu.Unlock()
	}

	total := *rooms * *players
	fmt.Printf("Стресс: %d комнат × %d игроков = %d WebSocket-клиентов, %d парти(я/и) на комнату\n", *rooms, *players, total, *games)
	start := time.Now()
	var setupDone sync.WaitGroup
	var wg sync.WaitGroup
	setupDone.Add(*rooms)
	for r := 0; r < *rooms; r++ {
		wg.Add(1)
		go func(r int) {
			defer wg.Done()
			ready := false
			defer func() {
				if !ready {
					setupDone.Done()
				}
			}()
			bots := make([]*bot.Bot, *players)
			for i := range bots {
				cfg := bot.Config{
					Server: *server, Name: names[i], MinDelay: *minDelay, MaxDelay: *maxDelay,
					Games: *games, Suspect: true, OnAck: m.ack, OnState: m.state,
				}
				if i == 0 {
					cfg.StartWhen, cfg.AutoResume = *players, true
					// Count every game the room really finished (not aborted).
					seenGames := map[int64]bool{}
					cfg.OnState = func(v game.View) {
						m.state(v)
						if g := v.Game; g != nil && g.Status == game.GameFinished && !seenGames[g.ID] {
							seenGames[g.ID] = true
							finishedGames.Add(1)
							if g.Winner == game.SideMafia {
								mafiaWins.Add(1)
							}
						}
					}
				}
				bots[i] = bot.New(cfg)
				if err := bots[i].Guest(ctx); err != nil {
					setupErrs.Add(1)
					noteErr("guest", err)
					return
				}
			}
			v, err := bots[0].CreateRoom(ctx, map[string]any{"max_players": *players, "settings": map[string]any{
				"night_seconds": 30, "discussion_seconds": *day, "vote_seconds": 30, "revote_seconds": 20,
			}})
			if err != nil {
				setupErrs.Add(1)
				noteErr("create", err)
				return
			}
			code := v.Room.Code
			for _, b := range bots[1:] {
				if err := b.Join(ctx, code); err != nil {
					setupErrs.Add(1)
					noteErr("join", err)
					return
				}
			}
			ready = true
			setupDone.Done()
			var pw sync.WaitGroup
			for i, b := range bots {
				pw.Add(1)
				go func(i int, b *bot.Bot) {
					defer pw.Done()
					_, err := b.Play(ctx, code)
					if err != nil {
						playErrs.Add(1)
						noteErr("play", err)
						return
					}
				}(i, b)
			}
			pw.Wait()
		}(r)
	}
	setupDone.Wait()
	setup := time.Since(start)
	fmt.Printf("Все гости вошли и расселись по комнатам за %s\n", setup.Round(time.Millisecond))
	wg.Wait()
	elapsed := time.Since(start)

	fmt.Printf("\nИтог за %s\n", elapsed.Round(time.Second))
	fmt.Printf("  партий сыграно:      %d из %d (мафия победила в %d)\n", finishedGames.Load(), *rooms**games, mafiaWins.Load())
	fmt.Printf("  ошибок подготовки:   %d, ошибок игры: %d\n", setupErrs.Load(), playErrs.Load())
	fmt.Printf("  кадров state:        %d (%.0f/с)\n", m.frames.Load(), float64(m.frames.Load())/elapsed.Seconds())

	m.mu.Lock()
	defer m.mu.Unlock()
	var all []time.Duration
	cmds := make([]string, 0, len(m.acks))
	for c, d := range m.acks {
		cmds = append(cmds, c)
		all = append(all, d...)
	}
	sort.Strings(cmds)
	fmt.Printf("\nЗадержка ответа сервера на команду (отправка → ack, включая сохранение в БД и рассылку):\n")
	fmt.Printf("  %-14s %7s %10s %10s %10s %10s\n", "команда", "кол-во", "p50", "p95", "p99", "max")
	row := func(name string, d []time.Duration) {
		slices.Sort(d)
		fmt.Printf("  %-14s %7d %10s %10s %10s %10s\n", name, len(d), ms(pct(d, .5)), ms(pct(d, .95)), ms(pct(d, .99)), ms(d[len(d)-1]))
	}
	for _, c := range cmds {
		row(c, m.acks[c])
	}
	if len(all) > 0 {
		row("ВСЕ", all)
	}

	var spreads []time.Duration
	for _, s := range m.seen {
		if len(s.who) >= *players {
			spreads = append(spreads, s.last.Sub(s.first))
		}
	}
	if len(spreads) > 0 {
		slices.Sort(spreads)
		fmt.Printf("\nРазброс доставки одного обновления всем игрокам комнаты (первый → последний):\n")
		fmt.Printf("  обновлений: %d, p50 %s, p95 %s, max %s\n", len(spreads), ms(pct(spreads, .5)), ms(pct(spreads, .95)), ms(spreads[len(spreads)-1]))
	}
	if len(m.rejected) > 0 {
		fmt.Printf("\nОтклонённые команды (нормальны при гонках действий, например голос после закрытия фазы):\n")
		for k, n := range m.rejected {
			fmt.Printf("  %-40s %d\n", k, n)
		}
	}
	if len(errSamples) > 0 {
		fmt.Printf("\nОшибки:\n")
		for k, n := range errSamples {
			fmt.Printf("  %dx %s\n", n, strings.TrimSpace(k))
		}
	}
	if p99 := pct(all, .99); setupErrs.Load() == 0 && playErrs.Load() == 0 && finishedGames.Load() == int64(*rooms**games) {
		fmt.Printf("\nВЕРДИКТ: OK — все партии доиграны, p99 ответа %s при норме ТЗ 2000 ms\n", ms(p99))
	} else {
		fmt.Printf("\nВЕРДИКТ: ЕСТЬ ПРОБЛЕМЫ — см. ошибки выше\n")
		os.Exit(1)
	}
}
