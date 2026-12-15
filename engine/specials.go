package engine

// playSpecial applies a special card. Target fields used:
// Order, TargetOrder, TargetPlayer, Category.
func (e *Engine) playSpecial(p *Player, a Action) error {
	card, ok := e.handCard(p, a.Card)
	if !ok || card.Kind != Special {
		return ErrBadAction
	}
	if err := e.applySpecial(p, card, a); err != nil {
		return err
	}
	p.RemoveCard(a.Card)
	e.discard = append(e.discard, card)
	p.Hand = append(p.Hand, e.drawCard())
	e.logEvent("special", p.ID, a.Order, card.Effect)
	e.endTurn(p)
	return nil
}

func (e *Engine) applySpecial(p *Player, card Card, a Action) error {
	switch card.Effect {
	case "freeze":
		o := e.orderByID(a.Order)
		if o == nil {
			return ErrBadAction
		}
		o.Frozen = true

	case "swap_turn":
		t := a.TargetPlayer
		if t < 0 || t >= len(e.players) || t == p.ID {
			return ErrBadAction
		}
		i, j := -1, -1
		for s, id := range e.seats {
			if id == p.ID {
				i = s
			}
			if id == t {
				j = s
			}
		}
		e.seats[i], e.seats[j] = e.seats[j], e.seats[i]

	case "change_hands":
		t := a.TargetPlayer
		if t < 0 || t >= len(e.players) || t == p.ID {
			return ErrBadAction
		}
		p.Hand, e.players[t].Hand = e.players[t].Hand, p.Hand

	case "minus_one_card":
		t := a.TargetPlayer
		if t < 0 || t >= len(e.players) {
			return ErrBadAction
		}
		q := e.players[t]
		if len(q.Hand) == 0 {
			return ErrBadAction
		}
		i := e.rng.Intn(len(q.Hand))
		c, _ := q.RemoveCard(i)
		e.discard = append(e.discard, c)

	case "plus_one_card":
		t := a.TargetPlayer
		if t < 0 || t >= len(e.players) {
			return ErrBadAction
		}
		e.players[t].Hand = append(e.players[t].Hand, e.drawCard())

	case "rotate_hourglass":
		o1 := e.orderByID(a.Order)
		o2 := e.orderByID(a.TargetOrder)
		if o1 == nil || o2 == nil || o1 == o2 {
			return ErrBadAction
		}
		o1.TimeLeft, o2.TimeLeft = o2.TimeLeft, o1.TimeLeft

	case "destroy_equipment":
		o := e.orderByID(a.Order)
		if o == nil || o.Equip == nil {
			return ErrBadAction
		}
		e.discard = append(e.discard, *o.Equip)
		o.Equip = nil

	case "throw_ingredient":
		o := e.orderByID(a.Order)
		if o == nil || len(o.Placed) == 0 {
			return ErrBadAction
		}
		last := o.Placed[len(o.Placed)-1]
		o.Placed = o.Placed[:len(o.Placed)-1]
		e.discard = append(e.discard, last)
		if o.Burn != nil && o.Burn.Card == last {
			o.Burn = nil
		}

	case "burn_kitchen":
		for _, o := range e.orders {
			e.discard = append(e.discard, o.Placed...)
			o.Placed = nil
			o.Burn = nil
		}

	default:
		return ErrBadAction
	}
	return nil
}
