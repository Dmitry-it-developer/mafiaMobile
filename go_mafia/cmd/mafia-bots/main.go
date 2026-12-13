// mafia-bots fills a room with scripted players.
//
//	# join bots to a room created on a phone:
//	go run ./cmd/mafia-bots -server http://localhost:8080 -room K7Q2MX -n 5
//
//	# or let bots play a whole game on their own (one of them is the owner):
//	go run ./cmd/mafia-bots -server http://localhost:8080 -create -n 7 -fast
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync"
	"time"

	"github.com/gomafia/server/internal/bot"
	"github.com/gomafia/server/internal/game"
)

var botNames = []string{"Бот Аркадий", "Бот Белла", "Бот Вадим", "Бот Галя", "Бот Денис", "Бот Ева",
	"Бот Жора", "Бот Зина", "Бот Игорь", "Бот Катя", "Бот Лёва", "Бот Маша"}

func main() {
	server := flag.String("server", "http://localhost:8080", "server base URL")
	room := flag.String("room", "", "join an existing room by code")
	create := flag.Bool("create", false, "create a room with a bot owner and play a full game")
	n := flag.Int("n", 5, "number of bots (with -create: total players including the owner bot)")
	mafia := flag.Int("mafia", 0, "mafia count for -create (0 = default)")
	fast := flag.Bool("fast", false, "owner bot skips the discussion")
	minDelay := flag.Duration("min-delay", 500*time.Millisecond, "min thinking time")
	maxDelay := flag.Duration("max-delay", 2500*time.Millisecond, "max thinking time")
	flag.Parse()

	if (*room == "") == !*create {
		log.Fatal("укажите -room CODE или -create")
	}
	if *n < 1 || *n > len(botNames) {
		log.Fatalf("-n должно быть от 1 до %d", len(botNames))
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	logf := func(format string, args ...any) { log.Printf(format, args...) }

	bots := make([]*bot.Bot, *n)
	for i := range bots {
		cfg := bot.Config{Server: *server, Name: botNames[i], MinDelay: *minDelay, MaxDelay: *maxDelay}
		if i == 0 {
			cfg.Logf = logf // one narrator is enough
			if *create {
				cfg.StartWhen, cfg.FastDay, cfg.AutoResume = *n, *fast, true
			}
		}
		bots[i] = bot.New(cfg)
		if err := bots[i].Guest(ctx); err != nil {
			log.Fatalf("гостевой вход: %v", err)
		}
	}

	code := *room
	if *create {
		req := map[string]any{"max_players": max(*n, game.MinPlayers), "settings": map[string]any{}}
		if *mafia > 0 {
			req["settings"] = map[string]any{"mafia_count": *mafia}
		}
		v, err := bots[0].CreateRoom(ctx, req)
		if err != nil {
			log.Fatalf("создание комнаты: %v", err)
		}
		code = v.Room.Code
		log.Printf("Комната %s создана (%s)", code, v.Room.InviteURL)
	}

	var wg sync.WaitGroup
	for i, b := range bots {
		if !(*create && i == 0) {
			if err := b.Join(ctx, code); err != nil {
				log.Fatalf("%s не смог войти: %v", botNames[i], err)
			}
			log.Printf("%s вошёл в комнату %s", botNames[i], code)
		}
		wg.Add(1)
		go func(i int, b *bot.Bot) {
			defer wg.Done()
			v, err := b.Play(ctx, code)
			if err != nil {
				log.Printf("%s: %v", botNames[i], err)
				return
			}
			if v.Me.Result != "" {
				log.Printf("%s (%s): %s", botNames[i], game.RoleTitle(v.Me.Role), v.Me.Result)
			}
		}(i, b)
	}
	wg.Wait()
	fmt.Println("Готово.")
}
