package engine

import (
	"fmt"
	"math/rand"
	"testing"
	"time"
)

func testCards() []Card {
	var cards []Card
	for _, cat := range []string{"dairy", "meat", "sugar"} {
		for i := 0; i < 30; i++ {
			cards = append(cards, Card{ID: cat, Kind: Ingredient, Name: cat, Category: cat})
		}
	}
	for _, tool := range []string{"pan", "knife"} {
		for i := 0; i < 15; i++ {
			cards = append(cards, Card{ID: tool, Kind: Equipment, Name: tool, Tool: tool})
		}
	}
	return cards
}

func testRecipes() []Recipe {
	rs := make([]Recipe, 0, 20)
	for i := 0; i < 20; i++ {
		rs = append(rs, Recipe{
			ID:          fmt.Sprintf("r%d", i),
			Name:        "Test Dish",
			Ingredients: map[string]int{"dairy": 1, "meat": 1},
			Equipment:   "pan",
		})
	}
	return rs
}

func newTest(t *testing.T, players int, mode Mode) *Engine {
	t.Helper()
	cfg := DefaultConfig()
	names := make([]string, players)
	for i := range names {
		names[i] = fmt.Sprintf("P%d", i)
	}
	return New(cfg, mode, testCards(), testRecipes(), names, 42)
}

func TestTurnWindowMiss(t *testing.T) {
	e := newTest(t, 3, ModeMischief)
	p0 := e.CurrentPlayer()
	if p0.ID != 0 {
		t.Fatalf("first player = %d", p0.ID)
	}
	e.Tick(4 * time.Second)
	if p0.Misses != 1 {
		t.Fatalf("misses = %d", p0.Misses)
	}
	if got := e.CurrentPlayer().ID; got != 1 {
		t.Fatalf("next player = %d", got)
	}
	e.Tick(4 * time.Second)
	e.Tick(4 * time.Second)
	if got := e.CurrentPlayer().ID; got != 0 {
		t.Fatalf("expected p0 again, got %d", got)
	}
	e.Tick(4 * time.Second)
	if !p0.Out {
		t.Fatal("p0 should be out after two misses")
	}
}

func TestBurnWarningFixed(t *testing.T) {
	e := newTest(t, 2, ModeMischief)
	p0 := e.CurrentPlayer()
	o := e.Orders()[0]
	p0.Hand = []Card{{ID: "sugar", Kind: Ingredient, Category: "sugar"}}
	if err := e.Apply(Action{Type: ActPlayIngredient, Card: 0, Order: o.ID}); err != nil {
		t.Fatal(err)
	}
	if o.Burn == nil {
		t.Fatal("expected a burn")
	}
	e.Tick(4 * time.Second) // p1 misses
	if e.CurrentPlayer().ID != 0 {
		t.Fatalf("expected p0, got %d", e.CurrentPlayer().ID)
	}
	p0.Coins = 1
	if err := e.Apply(Action{Type: ActFixBurn, Order: o.ID, Category: "dairy"}); err != nil {
		t.Fatal(err)
	}
	if o.Burn != nil {
		t.Fatal("burn not cleared")
	}
	if o.Count("dairy") != 1 {
		t.Fatalf("dairy = %d", o.Count("dairy"))
	}
	if p0.Coins != 0 {
		t.Fatalf("coins = %d", p0.Coins)
	}
	if e.Failed() != 0 {
		t.Fatal("order should not have failed")
	}
}

func TestBurnWarningFails(t *testing.T) {
	e := newTest(t, 2, ModeMischief)
	p0 := e.CurrentPlayer()
	o := e.Orders()[0]
	p0.Hand = []Card{{ID: "sugar", Kind: Ingredient, Category: "sugar"}}
	e.Apply(Action{Type: ActPlayIngredient, Card: 0, Order: o.ID})
	e.Tick(4 * time.Second) // p1 misses
	e.Tick(4 * time.Second) // p0 misses - turn over, burn unresolved
	if e.Failed() != 1 {
		t.Fatalf("failed = %d", e.Failed())
	}
	if len(e.Orders()) != 1 {
		t.Fatalf("expected the next order, got %d", len(e.Orders()))
	}
}

func deliveredEvent(e *Engine) bool {
	for _, ev := range e.Events() {
		if ev.Type == "delivered" {
			return true
		}
	}
	return false
}

func TestEquipmentCloser(t *testing.T) {
	e := newTest(t, 1, ModeMischief)
	e.cfg.Payout = [4]int{}
	p := e.CurrentPlayer()
	o := e.Orders()[0]

	p.Hand = []Card{{ID: "pan", Kind: Equipment, Tool: "pan"}}
	if err := e.Apply(Action{Type: ActPlayEquipment, Card: 0, Order: o.ID}); err == nil {
		t.Fatal("equipment before ingredients should be illegal")
	}
	p.Hand = []Card{{ID: "dairy", Kind: Ingredient, Category: "dairy"}}
	if err := e.Apply(Action{Type: ActPlayIngredient, Card: 0, Order: o.ID}); err != nil {
		t.Fatal(err)
	}
	p.Hand = []Card{{ID: "meat", Kind: Ingredient, Category: "meat"}}
	if err := e.Apply(Action{Type: ActPlayIngredient, Card: 0, Order: o.ID}); err != nil {
		t.Fatal(err)
	}
	p.Hand = []Card{{ID: "pan", Kind: Equipment, Tool: "pan"}}
	before := p.Coins
	if err := e.Apply(Action{Type: ActPlayEquipment, Card: 0, Order: o.ID}); err != nil {
		t.Fatal(err)
	}
	if p.Coins != before+1 {
		t.Fatalf("tip not paid: %d -> %d", before, p.Coins)
	}
	if !deliveredEvent(e) {
		t.Fatal("order not delivered")
	}
}

func TestEquipmentMismatchNoTip(t *testing.T) {
	e := newTest(t, 1, ModeMischief)
	p := e.CurrentPlayer()
	o := e.Orders()[0]
	p.Hand = []Card{{ID: "dairy", Kind: Ingredient, Category: "dairy"}}
	e.Apply(Action{Type: ActPlayIngredient, Card: 0, Order: o.ID})
	p.Hand = []Card{{ID: "meat", Kind: Ingredient, Category: "meat"}}
	e.Apply(Action{Type: ActPlayIngredient, Card: 0, Order: o.ID})
	p.Hand = []Card{{ID: "knife", Kind: Equipment, Tool: "knife"}}
	before := p.Coins
	if err := e.Apply(Action{Type: ActPlayEquipment, Card: 0, Order: o.ID}); err != nil {
		t.Fatal(err)
	}
	if p.Coins != before {
		t.Fatalf("wrong equipment must not tip: %d -> %d", before, p.Coins)
	}
	if !deliveredEvent(e) {
		t.Fatal("order should still be delivered")
	}
}

func TestKitchenClosed(t *testing.T) {
	e := newTest(t, 3, ModeMischief)
	e.cfg.OrderTime = time.Second
	e.orders[0].TimeLeft = time.Second
	e.Tick(3 * time.Second)
	closed := false
	saboteurCoins := -1
	for _, ev := range e.Events() {
		if ev.Detail == "delivered 0, failed 3" {
			closed = true
		}
		if ev.Type == "payout" && len(ev.Detail) > 0 && ev.Detail[0] == 's' {
			saboteurCoins = e.Player(ev.Player).Coins
		}
	}
	if !closed {
		t.Fatal("kitchen should have closed")
	}
	if saboteurCoins != 6 {
		t.Fatalf("saboteur coins = %d, want 6", saboteurCoins)
	}
}

func TestChefPayout(t *testing.T) {
	for d := 0; d <= 3; d++ {
		e := newTest(t, 3, ModeMischief)
		for _, p := range e.players {
			p.Role = RoleKing
		}
		e.delivered = d
		e.failed = 3 - d
		e.orders = nil
		e.ordersDrawn = e.cfg.OrdersPerService
		e.endService()
		for _, p := range e.players {
			if p.Coins != e.cfg.Payout[d] {
				t.Fatalf("delivered %d: player %d has %d, want %d", d, p.ID, p.Coins, e.cfg.Payout[d])
			}
		}
	}
}

func TestSaboteurPayout(t *testing.T) {
	cases := []struct{ delivered, failed, want int }{
		{3, 0, 1},
		{2, 1, 2},
		{1, 2, 4},
		{0, 3, 6},
	}
	for _, c := range cases {
		e := newTest(t, 3, ModeMischief)
		for _, p := range e.players {
			p.Role = RoleKing
		}
		e.players[0].Role = RoleSaboteur
		e.delivered = c.delivered
		e.failed = c.failed
		e.orders = nil
		e.ordersDrawn = e.cfg.OrdersPerService
		e.endService()
		if got := e.players[0].Coins; got != c.want {
			t.Fatalf("delivered %d failed %d: saboteur got %d, want %d", c.delivered, c.failed, got, c.want)
		}
		for _, p := range e.players[1:] {
			if p.Coins != e.cfg.Payout[c.delivered] {
				t.Fatalf("chef got %d, want %d", p.Coins, e.cfg.Payout[c.delivered])
			}
		}
	}
}

func TestVoteCaught(t *testing.T) {
	e := newTest(t, 3, ModeMystery)
	for _, p := range e.players {
		p.Role = RoleKing
	}
	e.players[0].Role = RoleSaboteur
	e.delivered = 1
	e.failed = 2
	e.orders = nil
	e.ordersDrawn = e.cfg.OrdersPerService
	e.endService()
	if e.Phase() != PhaseVote {
		t.Fatalf("phase = %v", e.Phase())
	}
	e.ApplyVote(1, 0)
	e.ApplyVote(2, 0)
	if e.players[0].Coins != 4 {
		t.Fatalf("saboteur coins = %d, want 4", e.players[0].Coins)
	}
	if e.players[1].Coins != 2 || e.players[2].Coins != 2 {
		t.Fatalf("cook coins = %d/%d, want 2/2", e.players[1].Coins, e.players[2].Coins)
	}
}

func TestVoteNotCaught(t *testing.T) {
	e := newTest(t, 3, ModeMystery)
	for _, p := range e.players {
		p.Role = RoleKing
	}
	e.players[0].Role = RoleSaboteur
	e.delivered = 1
	e.failed = 2
	e.orders = nil
	e.ordersDrawn = e.cfg.OrdersPerService
	e.endService()
	e.ApplyVote(1, 2)
	e.ApplyVote(2, 1)
	if e.players[0].Coins != 5 {
		t.Fatalf("saboteur coins = %d, want 5 (4 payout + 1 vote)", e.players[0].Coins)
	}
}

func TestRoleRotation(t *testing.T) {
	e := newTest(t, 5, ModeMystery)
	e.rotation = nil
	counts := map[int]int{}
	for i := 0; i < 5; i++ {
		e.assignRoles()
		for _, p := range e.players {
			if p.Role == RoleSaboteur {
				counts[p.ID]++
			}
		}
	}
	for id := 0; id < 5; id++ {
		if counts[id] != 1 {
			t.Fatalf("player %d was saboteur %d times, want 1", id, counts[id])
		}
	}
}

func TestRoleRotationTwoSaboteurs(t *testing.T) {
	e := newTest(t, 8, ModeMystery)
	e.rotation = nil
	counts := map[int]int{}
	for i := 0; i < 4; i++ {
		e.assignRoles()
		n := 0
		for _, p := range e.players {
			if p.Role == RoleSaboteur {
				counts[p.ID]++
				n++
			}
		}
		if n != 2 {
			t.Fatalf("saboteurs = %d, want 2", n)
		}
	}
	for id := 0; id < 8; id++ {
		if counts[id] != 1 {
			t.Fatalf("player %d was saboteur %d times, want 1", id, counts[id])
		}
	}
}

func TestIntermission(t *testing.T) {
	e := newTest(t, 3, ModeMischief)
	for _, p := range e.players {
		p.Role = RoleKing
	}
	e.delivered = 1
	e.failed = 2
	e.orders = nil
	e.ordersDrawn = e.cfg.OrdersPerService
	e.endService()
	if e.Phase() != PhaseIntermission {
		t.Fatalf("phase = %v, want intermission", e.Phase())
	}
	svc := e.Service()
	e.Tick(e.cfg.Intermission)
	if e.Service() != svc+1 {
		t.Fatalf("service = %d, want %d", e.Service(), svc+1)
	}
	if e.Phase() != PhasePlaying {
		t.Fatalf("phase = %v, want playing", e.Phase())
	}
}

func TestReplay(t *testing.T) {
	a := newTest(t, 4, ModeMystery)
	rng := rand.New(rand.NewSource(5))
	for i := 0; i < 300 && !a.Over(); i++ {
		switch a.Phase() {
		case PhasePlaying:
			a.Tick(time.Duration(rng.Intn(2000)) * time.Millisecond)
			if a.Phase() != PhasePlaying {
				continue
			}
			p := a.CurrentPlayer()
			if p == nil || len(p.Hand) == 0 {
				continue
			}
			_ = a.Apply(Action{Type: ActDiscard, Card: rng.Intn(len(p.Hand))})
		case PhaseVote:
			for _, p := range a.Players() {
				if a.Phase() != PhaseVote {
					break
				}
				if p.Role == RoleSaboteur {
					continue
				}
				if _, ok := a.Votes()[p.ID]; ok {
					continue
				}
				_ = a.ApplyVote(p.ID, (p.ID+1)%len(a.Players()))
			}
		case PhaseIntermission:
			a.Tick(250 * time.Millisecond)
		}
	}
	if len(a.Log()) == 0 {
		t.Fatal("empty log")
	}
	names := make([]string, len(a.Players()))
	for i, p := range a.Players() {
		names[i] = p.Name
	}
	b, err := Replay(a.cfg, a.mode, testCards(), testRecipes(), names, 42, a.Log())
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	// Catch up to the end of the original game.
	if a.Now() > b.Now() {
		b.Tick(a.Now() - b.Now())
	}
	ea, eb := a.Events(), b.Events()
	if len(ea) != len(eb) {
		t.Fatalf("replay event count %d != %d", len(eb), len(ea))
	}
	for i := range ea {
		if ea[i] != eb[i] {
			t.Fatalf("event %d differs:\n%v\n%v", i, ea[i], eb[i])
		}
	}
}

func TestDeterminism(t *testing.T) {
	a := newTest(t, 5, ModeMystery)
	b := newTest(t, 5, ModeMystery)
	rng := rand.New(rand.NewSource(11))
	for i := 0; i < 2000 && !a.Over(); i++ {
		switch a.Phase() {
		case PhasePlaying:
			d := time.Duration(rng.Intn(3000)) * time.Millisecond
			a.Tick(d)
			b.Tick(d)
			if a.Phase() != PhasePlaying {
				continue
			}
			p := a.CurrentPlayer()
			if p == nil || len(p.Hand) == 0 {
				continue
			}
			act := Action{Type: ActDiscard, Card: rng.Intn(len(p.Hand))}
			errA := a.Apply(act)
			errB := b.Apply(act)
			if (errA == nil) != (errB == nil) {
				t.Fatalf("step %d: engines diverged", i)
			}
		case PhaseVote:
			votes := a.Votes()
			for _, p := range a.Players() {
				if a.Phase() != PhaseVote {
					break // the tally or an early win ended the vote
				}
				if p.Role == RoleSaboteur {
					continue
				}
				if _, ok := votes[p.ID]; ok {
					continue
				}
				target := (p.ID + 1) % len(a.Players())
				if err := a.ApplyVote(p.ID, target); err != nil {
					t.Fatal(err)
				}
				if err := b.ApplyVote(p.ID, target); err != nil {
					t.Fatal(err)
				}
			}
		case PhaseIntermission:
			a.Tick(250 * time.Millisecond)
			b.Tick(250 * time.Millisecond)
		}
	}
	ea, eb := a.Events(), b.Events()
	if len(ea) != len(eb) {
		t.Fatalf("event logs differ in length: %d vs %d", len(ea), len(eb))
	}
	for i := range ea {
		if ea[i] != eb[i] {
			t.Fatalf("event %d differs:\n%v\n%v", i, ea[i], eb[i])
		}
	}
}
