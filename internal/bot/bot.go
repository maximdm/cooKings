// Package bot plays cooKINGS games automatically. It is used by the
// simulation command and by tests - it never touches engine internals.
package bot

import (
	"math/rand"
	"sort"
	"time"

	"cookings/engine"
)

const maxSteps = 1_000_000

// PlayGame runs a game to completion with simple heuristic players.
func PlayGame(e *engine.Engine, rng *rand.Rand) {
	for steps := 0; !e.Over() && steps < maxSteps; steps++ {
		switch e.Phase() {
		case engine.PhasePlaying:
			delay := time.Duration(rng.Int63n(int64(e.Config().TurnWindow)))
			e.Tick(delay)
			if e.Phase() != engine.PhasePlaying {
				continue
			}
			if !Act(e, rng) {
				// Let the current turn expire.
				e.Tick(e.TurnLeft())
			}
		case engine.PhaseVote:
			VoteAll(e, rng)
		case engine.PhaseIntermission:
			e.Tick(250 * time.Millisecond)
		}
	}
}

// Act performs one heuristic action for the current player.
func Act(e *engine.Engine, rng *rand.Rand) bool {
	p := e.CurrentPlayer()
	if p == nil {
		return false
	}
	if p.Role == engine.RoleSaboteur && rng.Float64() < 0.35 {
		if a, ok := sabotageAction(e, p); ok && e.Apply(a) == nil {
			return true
		}
	}
	if a, ok := fixAction(e, p); ok && e.Apply(a) == nil {
		return true
	}
	if a, ok := neededIngredient(e, p); ok && e.Apply(a) == nil {
		return true
	}
	if a, ok := equipmentAction(e, p); ok && e.Apply(a) == nil {
		return true
	}
	if a, ok := buyAction(e, p); ok && e.Apply(a) == nil {
		return true
	}
	if a, ok := specialAction(e, p, rng); ok && e.Apply(a) == nil {
		return true
	}
	if len(p.Hand) > 0 {
		i := rng.Intn(len(p.Hand))
		if e.Apply(engine.Action{Type: engine.ActDiscard, Card: i}) == nil {
			return true
		}
	}
	return false
}

// VoteAll casts a random vote for every cook who has not voted yet.
func VoteAll(e *engine.Engine, rng *rand.Rand) {
	if e.Phase() != engine.PhaseVote || len(e.Players()) < 2 {
		return
	}
	votes := e.Votes()
	for _, p := range e.Players() {
		if p.Role == engine.RoleSaboteur {
			continue
		}
		if _, ok := votes[p.ID]; ok {
			continue
		}
		target := rng.Intn(len(e.Players()))
		for target == p.ID {
			target = rng.Intn(len(e.Players()))
		}
		e.ApplyVote(p.ID, target)
	}
}

func fixAction(e *engine.Engine, p *engine.Player) (engine.Action, bool) {
	if p.Role == engine.RoleSaboteur || p.Coins < e.Config().FixCost {
		return engine.Action{}, false
	}
	for _, o := range e.Orders() {
		if o.Burn == nil || o.Burn.By != p.ID {
			continue
		}
		missing := o.Missing()
		cats := make([]string, 0, len(missing))
		for cat := range missing {
			cats = append(cats, cat)
		}
		if len(cats) == 0 {
			continue
		}
		sort.Strings(cats)
		return engine.Action{Type: engine.ActFixBurn, Order: o.ID, Category: cats[0]}, true
	}
	return engine.Action{}, false
}

func buyAction(e *engine.Engine, p *engine.Player) (engine.Action, bool) {
	if p.Coins < e.Config().BuyCost {
		return engine.Action{}, false
	}
	for _, o := range e.Orders() {
		if o.Bought || o.Equip != nil || o.Burn != nil {
			continue
		}
		missing := o.Missing()
		if len(missing) != 1 {
			continue
		}
		for cat, n := range missing {
			if n != 1 || hasIngredient(p, cat) {
				continue
			}
			return engine.Action{Type: engine.ActBuyIngredient, Order: o.ID, Category: cat}, true
		}
	}
	return engine.Action{}, false
}

func hasIngredient(p *engine.Player, cat string) bool {
	for _, c := range p.Hand {
		if c.Kind == engine.Ingredient && c.Category == cat {
			return true
		}
	}
	return false
}

func neededIngredient(e *engine.Engine, p *engine.Player) (engine.Action, bool) {
	var best *engine.Order
	bestMissing := 1 << 30
	for _, o := range e.Orders() {
		if o.Equip != nil || o.Burn != nil {
			continue
		}
		m := o.Missing()
		total := 0
		for _, n := range m {
			total += n
		}
		if total == 0 || total >= bestMissing {
			continue
		}
		for _, c := range p.Hand {
			if c.Kind == engine.Ingredient && m[c.Category] > 0 {
				best = o
				bestMissing = total
				break
			}
		}
	}
	if best == nil {
		return engine.Action{}, false
	}
	m := best.Missing()
	for i, c := range p.Hand {
		if c.Kind == engine.Ingredient && m[c.Category] > 0 {
			return engine.Action{Type: engine.ActPlayIngredient, Card: i, Order: best.ID}, true
		}
	}
	return engine.Action{}, false
}

func equipmentAction(e *engine.Engine, p *engine.Player) (engine.Action, bool) {
	for _, o := range e.Orders() {
		if o.Equip != nil || o.Burn != nil || !o.IngredientsComplete() {
			continue
		}
		for i, c := range p.Hand {
			if c.Kind == engine.Equipment && c.Tool == o.Recipe.Equipment {
				return engine.Action{Type: engine.ActPlayEquipment, Card: i, Order: o.ID}, true
			}
		}
		for i, c := range p.Hand {
			if c.Kind == engine.Equipment {
				return engine.Action{Type: engine.ActPlayEquipment, Card: i, Order: o.ID}, true
			}
		}
	}
	return engine.Action{}, false
}

func sabotageAction(e *engine.Engine, p *engine.Player) (engine.Action, bool) {
	for _, o := range e.Orders() {
		if o.Burn != nil || o.Equip != nil {
			continue
		}
		m := o.Missing()
		for i, c := range p.Hand {
			if c.Kind == engine.Ingredient && m[c.Category] == 0 {
				return engine.Action{Type: engine.ActPlayIngredient, Card: i, Order: o.ID}, true
			}
		}
	}
	for i, c := range p.Hand {
		if c.Kind == engine.Special && c.Effect == "burn_kitchen" {
			return engine.Action{Type: engine.ActPlaySpecial, Card: i}, true
		}
	}
	return engine.Action{}, false
}

func specialAction(e *engine.Engine, p *engine.Player, rng *rand.Rand) (engine.Action, bool) {
	for i, c := range p.Hand {
		if c.Kind != engine.Special {
			continue
		}
		switch c.Effect {
		case "freeze":
			var slowest *engine.Order
			for _, o := range e.Orders() {
				if !o.Frozen && (slowest == nil || o.TimeLeft < slowest.TimeLeft) {
					slowest = o
				}
			}
			if slowest != nil {
				return engine.Action{Type: engine.ActPlaySpecial, Card: i, Order: slowest.ID}, true
			}
		case "plus_one_card":
			return engine.Action{Type: engine.ActPlaySpecial, Card: i, TargetPlayer: p.ID}, true
		case "minus_one_card", "change_hands", "swap_turn":
			if t := randomOther(e, p, rng); t >= 0 {
				return engine.Action{Type: engine.ActPlaySpecial, Card: i, TargetPlayer: t}, true
			}
		case "rotate_hourglass":
			if len(e.Orders()) >= 2 {
				return engine.Action{Type: engine.ActPlaySpecial, Card: i, Order: e.Orders()[0].ID, TargetOrder: e.Orders()[1].ID}, true
			}
		case "destroy_equipment":
			for _, o := range e.Orders() {
				if o.Equip != nil {
					return engine.Action{Type: engine.ActPlaySpecial, Card: i, Order: o.ID}, true
				}
			}
		case "throw_ingredient":
			for _, o := range e.Orders() {
				if len(o.Placed) > 0 {
					return engine.Action{Type: engine.ActPlaySpecial, Card: i, Order: o.ID}, true
				}
			}
		case "burn_kitchen":
			return engine.Action{Type: engine.ActPlaySpecial, Card: i}, true
		}
	}
	return engine.Action{}, false
}

func randomOther(e *engine.Engine, p *engine.Player, rng *rand.Rand) int {
	n := len(e.Players())
	if n < 2 {
		return -1
	}
	t := rng.Intn(n)
	for t == p.ID {
		t = rng.Intn(n)
	}
	return t
}
