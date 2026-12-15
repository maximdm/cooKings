package server

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	qrcode "github.com/skip2/go-qrcode"

	"cookings"
	"cookings/engine"
	"cookings/web"
)

// Server hosts cooKINGS rooms over HTTP.
type Server struct {
	cfg     engine.Config
	cards   []engine.Card
	recipes []engine.Recipe
	// BotDelay is how long a bot "thinks" on its turn. Zero means instant.
	BotDelay time.Duration

	mu    sync.Mutex
	rooms map[string]*Room
	rng   *rand.Rand
}

// New creates a server with the game configuration and content.
func New(cfg engine.Config, cards []engine.Card, recipes []engine.Recipe) *Server {
	return &Server{
		cfg:     cfg,
		cards:   cards,
		recipes: recipes,
		rooms:   map[string]*Room{},
		rng:     rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Routes returns the HTTP handler.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/rooms", s.handleCreate)
	mux.HandleFunc("POST /api/rooms/{code}/join", s.handleJoin)
	mux.HandleFunc("POST /api/rooms/{code}/start", s.handleStart)
	mux.HandleFunc("GET /api/rooms/{code}/status", s.handleStatus)
	mux.HandleFunc("GET /api/rooms/{code}/events", s.handleEvents)
	mux.HandleFunc("POST /api/rooms/{code}/action", s.handleAction)
	mux.HandleFunc("POST /api/rooms/{code}/vote", s.handleVote)
	mux.HandleFunc("GET /api/rooms/{code}/log", s.handleLog)
	mux.HandleFunc("GET /static/{file}", s.handleStatic)
	mux.HandleFunc("GET /sw.js", s.handleServiceWorker)
	mux.HandleFunc("GET /art/{kind}/{file}", s.handleArt)
	mux.HandleFunc("GET /qr", s.handleQR)
	mux.HandleFunc("GET /api/info", s.handleInfo)
	mux.HandleFunc("GET /room/{code}", s.page("room.html"))
	mux.HandleFunc("GET /table/{code}", s.page("table.html"))
	mux.HandleFunc("GET /rules", s.page("rules.html"))
	mux.HandleFunc("GET /story", s.page("story.html"))
	mux.HandleFunc("GET /{$}", s.page("index.html"))
	return mux
}

func (s *Server) room(code string) *Room {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rooms[strings.ToUpper(code)]
}

func (s *Server) newCode() string {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ"
	s.mu.Lock()
	defer s.mu.Unlock()
	for {
		b := make([]byte, 4)
		for i := range b {
			b[i] = alphabet[s.rng.Intn(len(alphabet))]
		}
		code := string(b)
		if _, taken := s.rooms[code]; !taken {
			return code
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *Server) handleCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Seats int    `json:"seats"`
		Mode  string `json:"mode"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if req.Seats < 3 || req.Seats > 10 {
		req.Seats = 10
	}
	mode := engine.ModeMystery
	if req.Mode == "mischief" {
		mode = engine.ModeMischief
	}
	code := s.newCode()
	hostToken := newToken()
	room := newRoom(code, hostToken, mode, req.Seats, s.cfg, s.cards, s.recipes, s.BotDelay)
	room.onDone = func() {
		s.mu.Lock()
		delete(s.rooms, code)
		s.mu.Unlock()
	}
	s.mu.Lock()
	s.rooms[code] = room
	s.mu.Unlock()
	go room.loop()
	writeJSON(w, 200, map[string]any{"code": code, "hostToken": hostToken})
}

func (s *Server) handleJoin(w http.ResponseWriter, r *http.Request) {
	room := s.room(r.PathValue("code"))
	if room == nil {
		writeErr(w, http.StatusNotFound, "room not found")
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	name := strings.Join(strings.Fields(req.Name), " ")
	if name == "" {
		name = "Chef"
	}
	if runes := []rune(name); len(runes) > 20 {
		name = string(runes[:20])
	}
	seat, err := room.Join(name)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"token": seat.Token, "seat": seat.ID, "code": room.Code})
}

func (s *Server) handleStart(w http.ResponseWriter, r *http.Request) {
	room := s.room(r.PathValue("code"))
	if room == nil {
		writeErr(w, http.StatusNotFound, "room not found")
		return
	}
	var req struct {
		HostToken string `json:"hostToken"`
		Token     string `json:"token"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	allowed := req.HostToken == room.HostToken
	if !allowed && req.Token != "" {
		// The first joined player can start from their phone (no table screen).
		if seat := room.SeatByToken(req.Token); seat != nil && seat.ID == 0 {
			allowed = true
		}
	}
	if !allowed {
		writeErr(w, http.StatusForbidden, "only the host can start the game")
		return
	}
	if err := room.Start(); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	room := s.room(r.PathValue("code"))
	if room == nil {
		writeErr(w, http.StatusNotFound, "room not found")
		return
	}
	valid := false
	if token := r.URL.Query().Get("token"); token != "" {
		valid = room.SeatByToken(token) != nil
	}
	writeJSON(w, 200, map[string]any{
		"exists":    true,
		"started":   room.Started(),
		"validSeat": valid,
	})
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	room := s.room(r.PathValue("code"))
	if room == nil {
		http.NotFound(w, r)
		return
	}
	var seat *Seat
	if token := r.URL.Query().Get("token"); token != "" {
		seat = room.SeatByToken(token)
		if seat == nil {
			writeErr(w, http.StatusUnauthorized, "unknown player token")
			return
		}
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeErr(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	ch, cancel := room.Subscribe(seat)
	defer cancel()
	for {
		select {
		case <-r.Context().Done():
			return
		case msg, open := <-ch:
			if !open {
				return
			}
			fmt.Fprintf(w, "data: %s\n\n", msg)
			flusher.Flush()
		}
	}
}

func (s *Server) handleAction(w http.ResponseWriter, r *http.Request) {
	room := s.room(r.PathValue("code"))
	if room == nil {
		writeErr(w, http.StatusNotFound, "room not found")
		return
	}
	var req struct {
		Token        string `json:"token"`
		Type         string `json:"type"`
		Card         int    `json:"card"`
		Order        int    `json:"order"`
		TargetPlayer int    `json:"targetPlayer"`
		TargetOrder  int    `json:"targetOrder"`
		Category     string `json:"category"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	at, ok := actionType(req.Type)
	if !ok {
		writeErr(w, http.StatusBadRequest, "unknown action")
		return
	}
	a := engine.Action{
		Type: at, Card: req.Card, Order: req.Order,
		TargetPlayer: req.TargetPlayer, TargetOrder: req.TargetOrder, Category: req.Category,
	}
	if err := room.Action(req.Token, a); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (s *Server) handleVote(w http.ResponseWriter, r *http.Request) {
	room := s.room(r.PathValue("code"))
	if room == nil {
		writeErr(w, http.StatusNotFound, "room not found")
		return
	}
	var req struct {
		Token  string `json:"token"`
		Target int    `json:"target"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	if err := room.Vote(req.Token, req.Target); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"ok": true})
}

// handleLog returns the seed and input log needed to replay the game.
func (s *Server) handleLog(w http.ResponseWriter, r *http.Request) {
	room := s.room(r.PathValue("code"))
	if room == nil {
		writeErr(w, http.StatusNotFound, "room not found")
		return
	}
	room.mu.Lock()
	defer room.mu.Unlock()
	if room.eng == nil {
		writeErr(w, http.StatusBadRequest, "game not started")
		return
	}
	names := make([]string, len(room.eng.Players()))
	for i, p := range room.eng.Players() {
		names[i] = p.Name
	}
	mode := "mystery"
	if room.Mode == engine.ModeMischief {
		mode = "mischief"
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"seed":    room.seed,
		"mode":    mode,
		"players": names,
		"log":     room.eng.Log(),
	})
}

func actionType(s string) (engine.ActionType, bool) {
	switch s {
	case "ingredient":
		return engine.ActPlayIngredient, true
	case "equipment":
		return engine.ActPlayEquipment, true
	case "special":
		return engine.ActPlaySpecial, true
	case "buy":
		return engine.ActBuyIngredient, true
	case "fix":
		return engine.ActFixBurn, true
	case "discard":
		return engine.ActDiscard, true
	}
	return 0, false
}

func (s *Server) page(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := web.FS.ReadFile(name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(data)
	}
}

// handleServiceWorker serves the PWA service worker from the site root so its
// scope covers the whole game.
func (s *Server) handleServiceWorker(w http.ResponseWriter, r *http.Request) {
	data, err := web.FS.ReadFile("sw.js")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(data)
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	data, err := web.FS.ReadFile(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	switch {
	case strings.HasSuffix(name, ".css"):
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	case strings.HasSuffix(name, ".js"):
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	case strings.HasSuffix(name, ".html"):
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	case strings.HasSuffix(name, ".svg"):
		w.Header().Set("Content-Type", "image/svg+xml")
	}
	// Revalidate every load so a restarted server never serves a stale UI.
	w.Header().Set("Cache-Control", "no-cache")
	_, _ = w.Write(data)
}

var artFolders = map[string]string{
	"ingredient": "ingredient cards",
	"equipment":  "equipment cards",
	"special":    "special cards",
	"chef":       "chefs",
	"background": "backgrounds",
	"hourglass":  "hourglasses",
}

func (s *Server) handleArt(w http.ResponseWriter, r *http.Request) {
	folder, ok := artFolders[r.PathValue("kind")]
	if !ok {
		http.NotFound(w, r)
		return
	}
	name := r.PathValue("file")
	if un, err := url.PathUnescape(name); err == nil {
		name = un
	}
	data, err := assets.FS.ReadFile(folder + "/" + name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "max-age=86400")
	_, _ = w.Write(data)
}

// handleQR renders a QR code PNG for the data query parameter, so the table
// screen needs no external service.
func (s *Server) handleQR(w http.ResponseWriter, r *http.Request) {
	data := r.URL.Query().Get("data")
	if data == "" {
		http.NotFound(w, r)
		return
	}
	png, err := qrcode.Encode(data, qrcode.Medium, 256)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "cannot encode QR")
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "max-age=3600")
	_, _ = w.Write(png)
}

// handleInfo reports the LAN origin of this server so the table screen can
// show a QR code that phones can actually reach.
func (s *Server) handleInfo(w http.ResponseWriter, r *http.Request) {
	port := "8080"
	if _, p, err := net.SplitHostPort(r.Host); err == nil && p != "" {
		port = p
	}
	writeJSON(w, 200, map[string]any{"lanOrigin": lanOrigin(port)})
}

func lanOrigin(port string) string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return ""
	}
	best := ""
	bestRank := 1 << 30
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipnet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip := ipnet.IP.To4()
			if ip == nil {
				continue
			}
			// Prefer real LAN addresses over VPN / virtual adapters.
			rank := 5
			switch {
			case ip[0] == 192 && ip[1] == 168:
				rank = 0
			case ip[0] == 10:
				rank = 1
			case ip[0] == 172 && ip[1] >= 16 && ip[1] <= 31:
				rank = 2
			case ip[0] == 100 && ip[1] >= 64 && ip[1] <= 127:
				rank = 9 // CGNAT, e.g. Tailscale
			}
			if rank < bestRank {
				bestRank = rank
				best = "http://" + ip.String() + ":" + port
			}
		}
	}
	return best
}
