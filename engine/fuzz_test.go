package engine

import (
	"math/rand"
	"testing"
	"time"
)

// FuzzEngine throws random (often invalid) input at the engine. It must never
// panic, must keep its invariants, and must always terminate.
func FuzzEngine(f *testing.F) {
	for _, seed := range []int64{1, 42, 1234, -7, 99999} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, seed int64) {
		cfg := DefaultConfig()
		cfg.ServicesPerGame = 2
		cfg.Intermission = time.Second
		names := []string{"A", "B", "C", "D"}
		e := New(cfg, ModeMystery, testCards(), testRecipes(), names, seed)
		rng := rand.New(rand.NewSource(seed))

		for step := 0; step < 400 && !e.Over(); step++ {
			switch e.Phase() {
			case PhasePlaying:
				if rng.Intn(4) == 0 {
					e.Tick(time.Duration(rng.Intn(5000)) * time.Millisecond)
					break
				}
				_ = e.Apply(randomAction(rng, e))
			case PhaseIntermission:
				e.Tick(time.Duration(rng.Intn(1500)) * time.Millisecond)
			case PhaseVote:
				for _, p := range e.Players() {
					if e.Phase() != PhaseVote {
						break
					}
					if p.Role == RoleSaboteur {
						continue
					}
					if _, ok := e.Votes()[p.ID]; ok {
						continue
					}
					_ = e.ApplyVote(p.ID, (p.ID+1)%len(e.Players()))
				}
			}

			for _, p := range e.Players() {
				if p.Coins < 0 {
					t.Fatalf("seed %d step %d: negative coins for player %d", seed, step, p.ID)
				}
				if len(p.Hand) > 500 {
					t.Fatalf("seed %d step %d: hand exploded (%d)", seed, step, len(p.Hand))
				}
			}
			if n := len(e.Orders()); n > cfg.MaxOrdersOnTable {
				t.Fatalf("seed %d step %d: %d orders on the table", seed, step, n)
			}
		}
	})
}

func randomAction(rng *rand.Rand, e *Engine) Action {
	a := Action{
		Type:         ActionType(rng.Intn(6)),
		Card:         rng.Intn(10),
		TargetPlayer: rng.Intn(len(e.Players())),
	}
	if orders := e.Orders(); len(orders) > 0 {
		a.Order = orders[rng.Intn(len(orders))].ID
		a.TargetOrder = orders[rng.Intn(len(orders))].ID
	}
	cats := []string{"dairy", "meat", "sugar"}
	a.Category = cats[rng.Intn(len(cats))]
	return a
}
