package engine

import (
	"errors"
	"fmt"
	"sort"
)

// ActionType is the kind of a turn action.
type ActionType int

const (
	ActPlayIngredient ActionType = iota
	ActPlayEquipment
	ActPlaySpecial
	ActBuyIngredient
	ActFixBurn
	ActDiscard
)

// Action is one turn action.
type Action struct {
	Type         ActionType
	Card         int // hand index
	Order        int // order id
	TargetPlayer int
	TargetOrder  int
	Category     string
}

var (
	ErrNotNow    = errors.New("engine: not now")
	ErrBadAction = errors.New("engine: bad action")
	ErrCoins     = errors.New("engine: not enough coins")
)

// RemoveCard removes hand card i and returns it.
func (p *Player) RemoveCard(i int) (Card, bool) {
	if i < 0 || i >= len(p.Hand) {
		return Card{}, false
	}
	c := p.Hand[i]
	p.Hand = append(p.Hand[:i], p.Hand[i+1:]...)
	return c, true
}

// Apply performs a turn action for the current player.
func (e *Engine) Apply(a Action) error {
	if e.phase != PhasePlaying {
		return ErrNotNow
	}
	p := e.CurrentPlayer()
	if p == nil {
		return ErrNotNow
	}
	switch a.Type {
	case ActPlayIngredient:
		return e.playIngredient(p, a)
	case ActPlayEquipment:
		return e.playEquipment(p, a)
	case ActPlaySpecial:
		return e.playSpecial(p, a)
	case ActBuyIngredient:
		return e.buyIngredient(p, a)
	case ActFixBurn:
		return e.fixBurn(p, a)
	case ActDiscard:
		return e.discardCard(p, a)
	default:
		return ErrBadAction
	}
}

func (e *Engine) handCard(p *Player, i int) (Card, bool) {
	if i < 0 || i >= len(p.Hand) {
		return Card{}, false
	}
	return p.Hand[i], true
}

func (e *Engine) playIngredient(p *Player, a Action) error {
	card, ok := e.handCard(p, a.Card)
	if !ok || card.Kind != Ingredient {
		return ErrBadAction
	}
	o := e.orderByID(a.Order)
	if o == nil || o.Equip != nil || o.Burn != nil {
		return ErrBadAction
	}
	needed := o.Recipe.Ingredients[card.Category] - o.Count(card.Category)
	p.RemoveCard(a.Card)
	o.Placed = append(o.Placed, card)
	if needed <= 0 {
		o.Burn = &Burn{By: p.ID, Card: card, Turn: e.turns}
		e.log("burn", p.ID, o.ID, card.Category)
	} else {
		e.log("ingredient", p.ID, o.ID, card.Category)
	}
	p.Hand = append(p.Hand, e.drawCard())
	e.endTurn(p)
	return nil
}

func (e *Engine) playEquipment(p *Player, a Action) error {
	card, ok := e.handCard(p, a.Card)
	if !ok || card.Kind != Equipment {
		return ErrBadAction
	}
	o := e.orderByID(a.Order)
	if o == nil || o.Equip != nil || o.Burn != nil || !o.IngredientsComplete() {
		return ErrBadAction
	}
	p.RemoveCard(a.Card)
	eq := card
	o.Equip = &eq
	tip := 0
	if card.Tool == o.Recipe.Equipment || (o.Recipe.EquipmentAlt != "" && card.Tool == o.Recipe.EquipmentAlt) {
		tip = e.cfg.TipCoins
	}
	p.Coins += tip
	e.log("equipment", p.ID, o.ID, fmt.Sprintf("%s tip %d", card.Tool, tip))
	p.Hand = append(p.Hand, e.drawCard())
	svc := e.service
	e.resolveOrder(o, true, "equipment")
	p.Misses = 0
	if e.service == svc && e.phase == PhasePlaying {
		e.nextTurn()
	}
	return nil
}

func (e *Engine) discardCard(p *Player, a Action) error {
	c, ok := p.RemoveCard(a.Card)
	if !ok {
		return ErrBadAction
	}
	e.discard = append(e.discard, c)
	p.Hand = append(p.Hand, e.drawCard())
	e.log("discard", p.ID, 0, c.Name)
	e.endTurn(p)
	return nil
}

func (e *Engine) buyIngredient(p *Player, a Action) error {
	o := e.orderByID(a.Order)
	if o == nil || o.Bought || o.Equip != nil || o.Burn != nil {
		return ErrBadAction
	}
	if p.Coins < e.cfg.BuyCost {
		return ErrCoins
	}
	if o.Missing()[a.Category] <= 0 {
		return ErrBadAction
	}
	cat := a.Category
	c, ok := e.takeFromDrawPile(func(c Card) bool { return c.Kind == Ingredient && c.Category == cat })
	if !ok {
		return ErrBadAction
	}
	p.Coins -= e.cfg.BuyCost
	o.Bought = true
	o.Placed = append(o.Placed, c)
	e.log("buy", p.ID, o.ID, cat)
	e.endTurn(p)
	return nil
}

func (e *Engine) fixBurn(p *Player, a Action) error {
	o := e.orderByID(a.Order)
	if o == nil || o.Burn == nil || o.Burn.By != p.ID {
		return ErrBadAction
	}
	if p.Coins < e.cfg.FixCost {
		return ErrCoins
	}
	if o.Missing()[a.Category] <= 0 {
		return ErrBadAction
	}
	cat := a.Category
	c, ok := e.takeFromDrawPile(func(c Card) bool { return c.Kind == Ingredient && c.Category == cat })
	if !ok {
		return ErrBadAction
	}
	p.Coins -= e.cfg.FixCost
	wrong := o.Burn.Card
	for i, x := range o.Placed {
		if x == wrong {
			o.Placed = append(o.Placed[:i], o.Placed[i+1:]...)
			break
		}
	}
	e.discard = append(e.discard, wrong)
	o.Placed = append(o.Placed, c)
	o.Burn = nil
	e.log("fix", p.ID, o.ID, cat)
	e.endTurn(p)
	return nil
}

// ApplyVote records a vote during the vote phase. Only cooks vote.
func (e *Engine) ApplyVote(voter, target int) error {
	if e.phase != PhaseVote {
		return ErrNotNow
	}
	if voter < 0 || voter >= len(e.players) || target < 0 || target >= len(e.players) || voter == target {
		return ErrBadAction
	}
	if e.players[voter].Role == RoleSaboteur {
		return ErrBadAction
	}
	if _, ok := e.votes[voter]; ok {
		return ErrBadAction
	}
	e.votes[voter] = target
	e.log("vote", voter, 0, e.players[target].Name)
	cooks := 0
	for _, p := range e.players {
		if p.Role != RoleSaboteur {
			cooks++
		}
	}
	if len(e.votes) >= cooks {
		e.tallyVote()
	}
	return nil
}

func (e *Engine) tallyVote() {
	counts := map[int]int{}
	for _, t := range e.votes {
		counts[t]++
	}
	max := 0
	for _, c := range counts {
		if c > max {
			max = c
		}
	}
	var accused []int
	for id, c := range counts {
		if c == max {
			accused = append(accused, id)
		}
	}
	sort.Ints(accused)
	caught := false
	for _, id := range accused {
		if e.players[id].Role == RoleSaboteur {
			caught = true
		}
	}
	e.log("vote-result", -1, 0, fmt.Sprintf("accused %v caught %v", accused, caught))
	if caught {
		for _, p := range e.players {
			if p.Role != RoleSaboteur {
				p.Coins += e.cfg.VoteCook
				e.log("vote-pay", p.ID, 0, fmt.Sprintf("+%d", e.cfg.VoteCook))
			}
		}
	} else {
		for _, p := range e.players {
			if p.Role == RoleSaboteur {
				p.Coins += e.cfg.VoteSaboteur
				e.log("vote-pay", p.ID, 0, fmt.Sprintf("+%d", e.cfg.VoteSaboteur))
			}
		}
	}
	e.paySaboteurs()
	e.finishService()
}
