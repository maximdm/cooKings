// Command server hosts cooKINGS games over HTTP.
//
//	go run ./cmd/server
//	go run ./cmd/server -addr :9090 -turn-window 4s
package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"cookings/engine"
	"cookings/internal/content"
	"cookings/internal/server"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	dataPath := flag.String("data", "data/cooKINGS.full.json", "game data file")
	turnWindow := flag.Duration("turn-window", 15*time.Second, "time each player has for a turn")
	orderTime := flag.Duration("order-time", 90*time.Second, "time per order")
	botDelay := flag.Duration("bot-delay", 2*time.Second, "how long bots think on their turn")
	flag.Parse()

	f, err := content.Load(*dataPath)
	if err != nil {
		log.Fatal("load data: ", err)
	}
	cfg := engine.DefaultConfig()
	cfg.TurnWindow = *turnWindow
	cfg.OrderTime = *orderTime

	srv := server.New(cfg, f.PlayableCards(), f.EngineRecipes())
	srv.BotDelay = *botDelay
	log.Printf("cooKINGS server on http://localhost%s  (turn window %s, order time %s, bot delay %s)", *addr, *turnWindow, *orderTime, *botDelay)
	log.Fatal(http.ListenAndServe(*addr, srv.Routes()))
}
