package server

import (
	"encoding/json"

	"cookings/engine"
)

func jsonMarshal(v any) ([]byte, error) { return json.Marshal(v) }

// View is the state sent to one client. Secret data (hands, chef cards) is
// only included for the seat that owns it.
type View struct {
	Code             string       `json:"code"`
	Started          bool         `json:"started"`
	Phase            string       `json:"phase"` // lobby|playing|intermission|vote|over
	Service          int          `json:"service"`
	Delivered        int          `json:"delivered"`
	Failed           int          `json:"failed"`
	Current          int          `json:"current"`
	TurnLeft         float64      `json:"turnLeft"`
	TurnWindow       float64      `json:"turnWindow"`
	IntermissionLeft float64      `json:"intermissionLeft"`
	Orders           []OrderView  `json:"orders"`
	Players          []PlayerView `json:"players"`
	Me               *MeView      `json:"me,omitempty"`
	You              int          `json:"you"`
	Winner           int          `json:"winner"`
	Feed             []string     `json:"feed"`
	VoteOpen         bool         `json:"voteOpen"`
	Voted            bool         `json:"voted"`
	MaxSeats         int          `json:"maxSeats"`
	Mode             string       `json:"mode"`
	// Card piles.
	DeckCount      int    `json:"deckCount"`
	DiscardCount   int    `json:"discardCount"`
	DiscardTop     string `json:"discardTop"`
	OrderDeckCount int    `json:"orderDeckCount"`
	// CanStart is true for the first joined player while the room is in lobby.
	CanStart bool `json:"canStart"`
}

// OrderView is the public state of an order.
type OrderView struct {
	ID        int            `json:"id"`
	Name      string         `json:"name"`
	Cuisine   string         `json:"cuisine"`
	Fact      string         `json:"fact"`
	TimeLeft  float64        `json:"timeLeft"`
	Frozen    bool           `json:"frozen"`
	Equipment string         `json:"equipment"`
	Need      map[string]int `json:"need"`
	Placed    map[string]int `json:"placed"`
	// PlacedCards lists the ingredient categories on the dish, in order.
	PlacedCards  []string `json:"placedCards"`
	Burn         bool     `json:"burn"`
	BurnBy       int      `json:"burnBy"`
	Equip        string   `json:"equip"`
	EquipmentAlt string   `json:"equipmentAlt"`
	Complete     bool     `json:"complete"`
}

// PlayerView is the public state of a player.
type PlayerView struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Coins int    `json:"coins"`
	Hand  int    `json:"hand"`
	Bot   bool   `json:"bot"`
	Out   bool   `json:"out"`
}

// CardView is a card in your own hand.
type CardView struct {
	Kind     string `json:"kind"` // ingredient|equipment|special
	Name     string `json:"name"`
	Category string `json:"category,omitempty"`
	Tool     string `json:"tool,omitempty"`
	Effect   string `json:"effect,omitempty"`
}

// MeView is your private state.
type MeView struct {
	ID     int        `json:"id"`
	Name   string     `json:"name"`
	Coins  int        `json:"coins"`
	Role   string     `json:"role"`
	Hand   []CardView `json:"hand"`
	Out    bool       `json:"out"`
	Misses int        `json:"misses"`
}

// viewLocked builds the view for one seat. Caller holds r.mu.
func (r *Room) viewLocked(seat *Seat) View {
	v := View{
		Code:     r.Code,
		MaxSeats: r.MaxSeats,
		Current:  -1,
		You:      -1,
		Winner:   -1,
		Feed:     append([]string{}, r.feed...),
		Orders:   []OrderView{},
		Players:  []PlayerView{},
	}
	if r.Mode == engine.ModeMischief {
		v.Mode = "mischief"
	} else {
		v.Mode = "mystery"
	}
	if seat != nil {
		v.You = seat.ID
	}
	if r.eng == nil {
		v.Phase = "lobby"
		if seat != nil && seat.ID == 0 {
			v.CanStart = true
		}
		for i, s := range r.seats {
			if s != nil {
				v.Players = append(v.Players, PlayerView{ID: i, Name: s.Name})
			}
		}
		return v
	}

	v.Started = true
	v.Service = r.eng.Service()
	v.Delivered = r.eng.Delivered()
	v.Failed = r.eng.Failed()
	v.Winner = r.eng.Winner()
	v.DeckCount = r.eng.DrawPileCount()
	v.DiscardCount = r.eng.DiscardCount()
	if c, ok := r.eng.DiscardTop(); ok {
		v.DiscardTop = c.Name
	}
	v.OrderDeckCount = r.eng.OrderDeckCount()
	switch r.eng.Phase() {
	case engine.PhasePlaying:
		v.Phase = "playing"
	case engine.PhaseIntermission:
		v.Phase = "intermission"
		v.IntermissionLeft = r.eng.IntermissionLeft().Seconds()
	case engine.PhaseVote:
		v.Phase = "vote"
		v.VoteOpen = true
	case engine.PhaseGameOver:
		v.Phase = "over"
	}
	if cur := r.eng.CurrentPlayer(); cur != nil {
		v.Current = cur.ID
		v.TurnLeft = r.eng.TurnLeft().Seconds()
	}
	v.TurnWindow = r.cfg.TurnWindow.Seconds()
	for _, o := range r.eng.Orders() {
		ov := OrderView{
			ID:           o.ID,
			Name:         o.Recipe.Name,
			Cuisine:      o.Recipe.Cuisine,
			Fact:         o.Recipe.Fact,
			TimeLeft:     o.TimeLeft.Seconds(),
			Frozen:       o.Frozen,
			Equipment:    o.Recipe.Equipment,
			Need:         o.Recipe.Ingredients,
			Placed:       map[string]int{},
			Burn:         o.Burn != nil,
			BurnBy:       -1,
			EquipmentAlt: o.Recipe.EquipmentAlt,
			Complete:     o.IngredientsComplete(),
		}
		for _, c := range o.Placed {
			ov.Placed[c.Category]++
			ov.PlacedCards = append(ov.PlacedCards, c.Category)
		}
		if o.Burn != nil {
			ov.BurnBy = o.Burn.By
		}
		if o.Equip != nil {
			ov.Equip = o.Equip.Tool
		}
		v.Orders = append(v.Orders, ov)
	}
	for _, p := range r.eng.Players() {
		v.Players = append(v.Players, PlayerView{
			ID: p.ID, Name: p.Name, Coins: p.Coins, Hand: len(p.Hand), Bot: r.isBot(p.ID), Out: p.Out,
		})
	}
	if seat != nil {
		p := r.eng.Player(seat.ID)
		me := &MeView{
			ID: p.ID, Name: p.Name, Coins: p.Coins,
			Role: p.Role.String(), Out: p.Out, Misses: p.Misses,
			Hand: []CardView{},
		}
		for _, c := range p.Hand {
			cv := CardView{Name: c.Name}
			switch c.Kind {
			case engine.Ingredient:
				cv.Kind, cv.Category = "ingredient", c.Category
			case engine.Equipment:
				cv.Kind, cv.Tool = "equipment", c.Tool
			case engine.Special:
				cv.Kind, cv.Effect = "special", c.Effect
			}
			me.Hand = append(me.Hand, cv)
		}
		if r.eng.Phase() == engine.PhaseVote {
			_, v.Voted = r.eng.Votes()[p.ID]
		}
		v.Me = me
	}
	return v
}
