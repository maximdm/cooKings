package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cookings/engine"
)

func testServer() *Server {
	var cards []engine.Card
	for _, cat := range []string{"dairy", "meat", "rice", "seafood"} {
		for i := 0; i < 20; i++ {
			cards = append(cards, engine.Card{ID: cat, Kind: engine.Ingredient, Category: cat})
		}
	}
	for _, tool := range []string{"pan", "knife", "oven", "blender"} {
		for i := 0; i < 10; i++ {
			cards = append(cards, engine.Card{ID: tool, Kind: engine.Equipment, Tool: tool})
		}
	}
	var recipes []engine.Recipe
	for i := 0; i < 20; i++ {
		recipes = append(recipes, engine.Recipe{
			ID: "r", Name: "Dish", Ingredients: map[string]int{"dairy": 1}, Equipment: "pan",
		})
	}
	return New(engine.DefaultConfig(), cards, recipes)
}

func doJSON(t *testing.T, h http.Handler, method, path string, body any) (int, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestCreateJoinStart(t *testing.T) {
	s := testServer()
	h := s.Routes()

	code, out := doJSON(t, h, "POST", "/api/rooms", map[string]any{"seats": 4, "mode": "mystery"})
	if code != 200 || out["code"] == nil || out["hostToken"] == nil {
		t.Fatalf("create: %d %v", code, out)
	}
	roomCode := out["code"].(string)
	hostToken := out["hostToken"].(string)

	code, out = doJSON(t, h, "POST", "/api/rooms/"+roomCode+"/join", map[string]any{"name": "Alice"})
	if code != 200 || out["token"] == nil {
		t.Fatalf("join: %d %v", code, out)
	}
	alice := out["token"].(string)
	if int(out["seat"].(float64)) != 0 {
		t.Fatalf("seat = %v", out["seat"])
	}
	code, _ = doJSON(t, h, "POST", "/api/rooms/"+roomCode+"/join", map[string]any{"name": "Bob"})
	if code != 200 {
		t.Fatalf("second join: %d", code)
	}

	code, _ = doJSON(t, h, "POST", "/api/rooms/"+roomCode+"/start", map[string]any{"hostToken": "nope"})
	if code != http.StatusForbidden {
		t.Fatalf("start with bad host = %d, want 403", code)
	}
	code, _ = doJSON(t, h, "POST", "/api/rooms/"+roomCode+"/start", map[string]any{"hostToken": hostToken})
	if code != 200 {
		t.Fatalf("start = %d", code)
	}
	code, out = doJSON(t, h, "GET", "/api/rooms/"+roomCode+"/log", nil)
	if code != 200 || out["seed"] == nil || out["log"] == nil {
		t.Fatalf("log endpoint: %d %v", code, out)
	}
	code, _ = doJSON(t, h, "POST", "/api/rooms/"+roomCode+"/join", map[string]any{"name": "Late"})
	if code != http.StatusBadRequest {
		t.Fatalf("join after start = %d, want 400", code)
	}

	// Only the current player may act.
	room := s.room(roomCode)
	room.mu.Lock()
	cur := room.eng.CurrentPlayer()
	room.mu.Unlock()
	if cur == nil {
		t.Fatal("no current player")
	}
	if cur.ID != 0 {
		t.Fatalf("expected seat 0 to start, got %d", cur.ID)
	}
	bob := room.seats[1].Token
	code, _ = doJSON(t, h, "POST", "/api/rooms/"+roomCode+"/action", map[string]any{
		"token": bob, "type": "discard", "card": 0,
	})
	if code != http.StatusBadRequest {
		t.Fatalf("non-current discard = %d, want 400", code)
	}
	code, _ = doJSON(t, h, "POST", "/api/rooms/"+roomCode+"/action", map[string]any{
		"token": alice, "type": "discard", "card": 0,
	})
	if code != 200 {
		t.Fatalf("current player discard = %d", code)
	}
}

func TestFirstPlayerCanStart(t *testing.T) {
	s := testServer()
	h := s.Routes()
	_, out := doJSON(t, h, "POST", "/api/rooms", map[string]any{"seats": 3})
	roomCode := out["code"].(string)
	_, out = doJSON(t, h, "POST", "/api/rooms/"+roomCode+"/join", map[string]any{"name": "Alice"})
	alice := out["token"].(string)
	_, out = doJSON(t, h, "POST", "/api/rooms/"+roomCode+"/join", map[string]any{"name": "Bob"})
	bob := out["token"].(string)

	code, _ := doJSON(t, h, "POST", "/api/rooms/"+roomCode+"/start", map[string]any{"token": bob})
	if code != http.StatusForbidden {
		t.Fatalf("second player start = %d, want 403", code)
	}
	code, _ = doJSON(t, h, "POST", "/api/rooms/"+roomCode+"/start", map[string]any{"token": alice})
	if code != 200 {
		t.Fatalf("first player start = %d, want 200", code)
	}
}

func TestArtAndInfo(t *testing.T) {
	s := testServer()
	h := s.Routes()

	req := httptest.NewRequest("GET", "/api/info", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("info = %d", rec.Code)
	}

	req = httptest.NewRequest("GET", "/art/ingredient/dairy.svg", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("art = %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "image/svg+xml" {
		t.Fatalf("content type = %q", ct)
	}

	req = httptest.NewRequest("GET", "/art/ingredient/nope.svg", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("missing art = %d, want 404", rec.Code)
	}
}

func TestRoomCleanup(t *testing.T) {
	s := testServer()
	room := newRoom("TEST", "host", engine.ModeMischief, 3, s.cfg, s.cards, s.recipes, 0)
	done := make(chan struct{})
	room.onDone = func() { close(done) }
	go room.loop()
	room.mu.Lock()
	room.started = true
	room.finished = time.Now().Add(-roomTTL - time.Minute)
	room.mu.Unlock()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("room was not cleaned up")
	}
}

func TestViewPrivacy(t *testing.T) {
	s := testServer()
	h := s.Routes()
	_, out := doJSON(t, h, "POST", "/api/rooms", map[string]any{"seats": 3})
	roomCode := out["code"].(string)
	_, out = doJSON(t, h, "POST", "/api/rooms/"+roomCode+"/join", map[string]any{"name": "Alice"})
	seat := s.room(roomCode).seats[0]
	_ = seat
	room := s.room(roomCode)
	if err := room.Start(); err != nil {
		t.Fatal(err)
	}
	room.mu.Lock()
	defer room.mu.Unlock()
	public := room.viewLocked(nil)
	if public.Me != nil {
		t.Fatal("public view must not contain a hand")
	}
	private := room.viewLocked(room.seats[0])
	if private.Me == nil || len(private.Me.Hand) == 0 {
		t.Fatal("seat view must contain the hand")
	}
	if private.Me.Role == "" {
		t.Fatal("seat view must contain the chef card")
	}
	if len(public.Players) != 3 {
		t.Fatalf("players = %d", len(public.Players))
	}
}
