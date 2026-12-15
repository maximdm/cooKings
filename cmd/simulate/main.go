// Command simulate plays cooKINGS games with bot players.
//
//	go run ./cmd/simulate -players 10 -games 20
//	go run ./cmd/simulate -data data/cooKINGS.playtest.json -players 4 -v
package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"time"

	"cookings/engine"
	"cookings/internal/bot"
	"cookings/internal/content"
)

func main() {
	dataPath := flag.String("data", "data/cooKINGS.full.json", "game data file")
	players := flag.Int("players", 10, "number of players")
	seed := flag.Int64("seed", 1, "random seed")
	games := flag.Int("games", 1, "number of games")
	mystery := flag.Bool("mystery", true, "Mystery mode (hidden saboteur); false for Mischief")
	verbose := flag.Bool("v", false, "print the event log of the first game")
	flag.Parse()

	f, err := content.Load(*dataPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "load data:", err)
		os.Exit(1)
	}
	cards := f.PlayableCards()
	recipes := f.EngineRecipes()

	names := make([]string, *players)
	for i := range names {
		names[i] = fmt.Sprintf("Chef %d", i+1)
	}
	mode := engine.ModeMystery
	if !*mystery {
		mode = engine.ModeMischief
	}
	cfg := engine.DefaultConfig()

	var totalCoins int
	var totalClock time.Duration
	for g := 0; g < *games; g++ {
		gameSeed := *seed + int64(g)
		e := engine.New(cfg, mode, cards, recipes, names, gameSeed)
		rng := rand.New(rand.NewSource(gameSeed))
		bot.PlayGame(e, rng)

		coins := 0
		for _, p := range e.Players() {
			coins += p.Coins
		}
		totalCoins += coins
		totalClock += e.Now()

		delivered, failed := 0, 0
		for _, ev := range e.Events() {
			switch ev.Type {
			case "delivered":
				delivered++
			case "failed":
				failed++
			}
		}
		if !e.Over() {
			fmt.Printf("game %2d seed %d: UNFINISHED after %d services\n", g+1, gameSeed, e.Service())
			continue
		}
		fmt.Printf("game %2d seed %d: winner %-8s coins %2d  services %d  delivered %d failed %d  clock %s\n",
			g+1, gameSeed, e.Player(e.Winner()).Name, e.Player(e.Winner()).Coins,
			e.Service(), delivered, failed, e.Now().Truncate(time.Second))

		if *verbose && g == 0 {
			for _, ev := range e.Events() {
				fmt.Printf("  %8s %-14s p%-3d o%-3d %s\n", ev.At.Truncate(time.Second), ev.Type, ev.Player, ev.Order, ev.Detail)
			}
		}
	}
	if *games > 1 {
		fmt.Printf("\naverage coins in play: %.1f   average clock: %s\n",
			float64(totalCoins)/float64(*games), (totalClock / time.Duration(*games)).Truncate(time.Second))
	}
}
