package engine

import (
	"fmt"
	"math/rand"
	"sort"
	"time"
)

// Engine is a deterministic cooKINGS game. All time is virtual: callers
// advance it with Tick, so the same seed and the same calls always produce
// the same game.
type Engine struct {
	cfg  Config
	mode Mode
	rng  *rand.Rand

	players  []*Player
	seats    []int // player ids in turn order
	turnSeat int
	turnLeft time.Duration
	turns    int
	now      time.Duration

	drawPile  []Card
	discard   []Card
	orderDeck []Recipe

	orders           []*Order
	orderSeq         int
	ordersDrawn      int
	delivered        int
	failed           int
	service          int
	phase            Phase
	closed           bool
	intermissionLeft time.Duration

	rotation []int // fair saboteur rotation queue
	votes    map[int]int
	events   []Event
	log      []LogEntry
	winner   int
}

// New creates a game. cards are the playable cards (ingredients, equipment,
// specials), recipes the order deck. names are the players.
func New(cfg Config, mode Mode, cards []Card, recipes []Recipe, names []string, seed int64) *Engine {
	e := &Engine{
		cfg:     cfg,
		mode:    mode,
		rng:     rand.New(rand.NewSource(seed)),
		players: make([]*Player, len(names)),
		seats:   make([]int, len(names)),
		winner:  -1,
	}
	for i, n := range names {
		e.players[i] = &Player{ID: i, Name: n}
		e.seats[i] = i
	}
	e.drawPile = append([]Card(nil), cards...)
	e.shuffle(e.drawPile)
	e.orderDeck = append([]Recipe(nil), recipes...)
	e.rng.Shuffle(len(e.orderDeck), func(i, j int) {
		e.orderDeck[i], e.orderDeck[j] = e.orderDeck[j], e.orderDeck[i]
	})
	e.startService()
	return e
}

func (e *Engine) shuffle(cards []Card) {
	e.rng.Shuffle(len(cards), func(i, j int) { cards[i], cards[j] = cards[j], cards[i] })
}

// --- accessors ---------------------------------------------------------

// Config returns the game configuration.
func (e *Engine) Config() Config { return e.cfg }

// Mode returns the game mode.
func (e *Engine) Mode() Mode { return e.mode }

// Phase returns the current phase.
func (e *Engine) Phase() Phase { return e.phase }

// Service returns the current service number (1-based).
func (e *Engine) Service() int { return e.service }

// Delivered returns the delivered orders of the current service.
func (e *Engine) Delivered() int { return e.delivered }

// Failed returns the failed orders of the current service.
func (e *Engine) Failed() int { return e.failed }

// KitchenClosed reports whether every order of the service failed.
func (e *Engine) KitchenClosed() bool { return e.closed }

// Winner returns the winning player id, or -1.
func (e *Engine) Winner() int { return e.winner }

// Over reports whether the game is finished.
func (e *Engine) Over() bool { return e.phase == PhaseGameOver }

// Events returns the game log.
func (e *Engine) Events() []Event { return e.events }

// Player returns a player by id.
func (e *Engine) Player(id int) *Player { return e.players[id] }

// Players returns all players.
func (e *Engine) Players() []*Player { return e.players }

// Orders returns the active orders.
func (e *Engine) Orders() []*Order { return e.orders }

// CurrentPlayer returns whose turn it is, or nil.
func (e *Engine) CurrentPlayer() *Player {
	if e.phase != PhasePlaying || e.turnSeat < 0 || e.turnSeat >= len(e.seats) {
		return nil
	}
	return e.players[e.seats[e.turnSeat]]
}

// TurnLeft returns the remaining time of the current turn window.
func (e *Engine) TurnLeft() time.Duration { return e.turnLeft }

// Now returns the virtual clock.
func (e *Engine) Now() time.Duration { return e.now }

// DrawPileCount returns how many playable cards are left in the draw pile.
func (e *Engine) DrawPileCount() int { return len(e.drawPile) }

// DiscardCount returns how many cards are in the discard pile.
func (e *Engine) DiscardCount() int { return len(e.discard) }

// DiscardTop returns the top card of the discard pile.
func (e *Engine) DiscardTop() (Card, bool) {
	if len(e.discard) == 0 {
		return Card{}, false
	}
	return e.discard[len(e.discard)-1], true
}

// OrderDeckCount returns how many order cards are left.
func (e *Engine) OrderDeckCount() int { return len(e.orderDeck) }

// Votes returns the votes cast so far in the vote phase.
func (e *Engine) Votes() map[int]int {
	out := make(map[int]int, len(e.votes))
	for k, v := range e.votes {
		out[k] = v
	}
	return out
}

// IntermissionLeft returns the remaining pause before the next service.
func (e *Engine) IntermissionLeft() time.Duration { return e.intermissionLeft }

func (e *Engine) logEvent(typ string, player, order int, detail string) {
	e.events = append(e.events, Event{At: e.now, Type: typ, Player: player, Order: order, Detail: detail})
}

// --- service loop ------------------------------------------------------

func (e *Engine) startService() {
	e.service++
	e.orders = nil
	e.orderSeq = 0
	e.ordersDrawn = 0
	e.delivered = 0
	e.failed = 0
	e.closed = false
	e.votes = nil
	e.intermissionLeft = 0
	e.phase = PhasePlaying
	hand := HandSize(len(e.players))
	for _, p := range e.players {
		p.Out = false
		p.Misses = 0
		for len(p.Hand) < hand {
			p.Hand = append(p.Hand, e.drawCard())
		}
	}
	e.assignRoles()
	e.turnSeat = -1
	e.turns = 0
	e.nextTurn()
	e.drawOrder()
	roles := make([]string, len(e.players))
	for i, p := range e.players {
		roles[i] = p.Name + ":" + p.Role.String()
	}
	e.logEvent("service", -1, 0, fmt.Sprintf("service %d - %v", e.service, roles))
}

func (e *Engine) drawOrder() {
	if e.ordersDrawn >= e.cfg.OrdersPerService {
		return
	}
	if len(e.orderDeck) == 0 {
		// No orders left: behave as if the service were fully drawn.
		e.ordersDrawn = e.cfg.OrdersPerService
		return
	}
	r := e.orderDeck[0]
	e.orderDeck = e.orderDeck[1:]
	t := time.Duration(r.TimeSeconds) * time.Second
	if t <= 0 {
		t = e.cfg.OrderTime
	}
	e.orderSeq++
	o := &Order{ID: e.orderSeq, Recipe: r, TimeLeft: t}
	e.orders = append(e.orders, o)
	e.ordersDrawn++
	e.logEvent("order", -1, o.ID, r.Name)
}

func (e *Engine) removeOrder(o *Order) {
	for i, x := range e.orders {
		if x == o {
			e.orders = append(e.orders[:i], e.orders[i+1:]...)
			return
		}
	}
}

func (e *Engine) resolveOrder(o *Order, delivered bool, why string) {
	e.removeOrder(o)
	for _, c := range o.Placed {
		e.discard = append(e.discard, c)
	}
	if o.Equip != nil {
		e.discard = append(e.discard, *o.Equip)
	}
	if delivered {
		e.delivered++
		e.logEvent("delivered", -1, o.ID, why)
		for _, x := range e.orders {
			x.Frozen = false
		}
	} else {
		e.failed++
		e.logEvent("failed", -1, o.ID, why)
		if e.failed >= e.cfg.OrdersPerService {
			e.closed = true
		}
	}
	if e.ordersDrawn < e.cfg.OrdersPerService {
		e.drawOrder()
	}
	if len(e.orders) == 0 && e.ordersDrawn >= e.cfg.OrdersPerService {
		e.endService()
	}
}

func (e *Engine) failOrder(o *Order, why string) {
	if e.phase != PhasePlaying {
		return
	}
	e.resolveOrder(o, false, why)
}

func (e *Engine) endService() {
	e.logEvent("service-end", -1, 0, fmt.Sprintf("delivered %d, failed %d", e.delivered, e.failed))
	for _, p := range e.players {
		if p.Role == RoleSaboteur {
			continue
		}
		pay := e.cfg.Payout[e.delivered]
		p.Coins += pay
		e.logEvent("payout", p.ID, 0, fmt.Sprintf("chef +%d", pay))
	}
	if e.mode == ModeMystery {
		e.phase = PhaseVote
		e.votes = map[int]int{}
		e.logEvent("vote-open", -1, 0, "")
		return
	}
	e.paySaboteurs()
	e.finishService()
}

func (e *Engine) paySaboteurs() {
	for _, p := range e.players {
		if p.Role != RoleSaboteur {
			continue
		}
		pay := 0
		if e.delivered >= e.cfg.OrdersPerService {
			pay += e.cfg.SaboteurPerfect
		}
		pay += e.failed * e.cfg.SaboteurPerFail
		p.Coins += pay
		e.logEvent("payout", p.ID, 0, fmt.Sprintf("saboteur +%d", pay))
	}
}

func (e *Engine) finishService() {
	for _, p := range e.players {
		e.logEvent("reveal", p.ID, 0, p.Role.String())
	}
	best := -1
	for _, p := range e.players {
		if p.Coins >= e.cfg.TargetCoins && (best == -1 || p.Coins > e.players[best].Coins) {
			best = p.ID
		}
	}
	if best >= 0 {
		e.win(best)
		return
	}
	if e.service >= e.cfg.ServicesPerGame {
		max := -1
		for _, p := range e.players {
			if p.Coins > max {
				max = p.Coins
			}
		}
		var leaders []int
		for _, p := range e.players {
			if p.Coins == max {
				leaders = append(leaders, p.ID)
			}
		}
		if len(leaders) == 1 {
			e.win(leaders[0])
			return
		}
		e.logEvent("tie", -1, 0, "extra service")
	}
	if e.cfg.Intermission > 0 {
		e.phase = PhaseIntermission
		e.intermissionLeft = e.cfg.Intermission
		e.logEvent("intermission", -1, 0, e.cfg.Intermission.String())
		return
	}
	e.startService()
}

func (e *Engine) win(id int) {
	e.winner = id
	e.phase = PhaseGameOver
	e.logEvent("game-over", id, 0, e.players[id].Name)
}

// --- time and turns ----------------------------------------------------

// Tick advances the virtual clock. It expires order timers and the turn
// window, exactly as the rules do.
func (e *Engine) Tick(d time.Duration) {
	if e.phase == PhaseIntermission {
		step := d
		if e.intermissionLeft < step {
			step = e.intermissionLeft
		}
		e.now += step
		e.intermissionLeft -= step
		d -= step
		if e.intermissionLeft <= 0 {
			e.startService()
		}
		if d <= 0 {
			return
		}
	}
	for d > 0 && e.phase == PhasePlaying {
		step := d
		if e.turnLeft < step {
			step = e.turnLeft
		}
		for _, o := range e.orders {
			if !o.Frozen && o.TimeLeft < step {
				step = o.TimeLeft
			}
		}
		if step > 0 {
			e.now += step
			e.turnLeft -= step
			for _, o := range e.orders {
				if !o.Frozen {
					o.TimeLeft -= step
				}
			}
			d -= step
		}
		expired := make([]*Order, 0, len(e.orders))
		for _, o := range e.orders {
			if !o.Frozen && o.TimeLeft <= 0 {
				expired = append(expired, o)
			}
		}
		for _, o := range expired {
			e.failOrder(o, "time")
		}
		if e.phase != PhasePlaying {
			return
		}
		if e.turnLeft <= 0 {
			e.missTurn()
		}
	}
}

func (e *Engine) missTurn() {
	p := e.CurrentPlayer()
	if p == nil {
		return
	}
	p.Misses++
	e.logEvent("miss", p.ID, 0, "")
	if p.Misses >= 2 {
		p.Out = true
		e.logEvent("out", p.ID, 0, "")
		e.failBurnsOf(p)
	}
	e.nextTurn()
}

func (e *Engine) failBurnsOf(p *Player) {
	var burning []*Order
	for _, o := range e.orders {
		if o.Burn != nil && o.Burn.By == p.ID {
			burning = append(burning, o)
		}
	}
	for _, o := range burning {
		e.failOrder(o, "burn")
	}
}

func (e *Engine) nextTurn() {
	e.resolveBurnAtTurnEnd()
	if e.phase != PhasePlaying {
		return
	}
	active := 0
	for _, p := range e.players {
		if !p.Out {
			active++
		}
	}
	if active == 0 {
		// Nobody left: fail the remaining orders and close the service.
		remaining := append([]*Order(nil), e.orders...)
		for _, o := range remaining {
			e.failOrder(o, "no players")
		}
		return
	}
	for i := 0; i < len(e.seats); i++ {
		e.turnSeat = (e.turnSeat + 1) % len(e.seats)
		if !e.players[e.seats[e.turnSeat]].Out {
			e.turns++
			e.turnLeft = e.cfg.TurnWindow
			return
		}
	}
}

func (e *Engine) resolveBurnAtTurnEnd() {
	p := e.CurrentPlayer()
	if p == nil {
		return
	}
	var burning []*Order
	for _, o := range e.orders {
		if o.Burn != nil && o.Burn.By == p.ID && o.Burn.Turn < e.turns {
			burning = append(burning, o)
		}
	}
	for _, o := range burning {
		e.failOrder(o, "burn")
	}
}

// endTurn is called after a successful playing action.
func (e *Engine) endTurn(p *Player) {
	p.Misses = 0
	e.nextTurn()
}

// --- card handling -----------------------------------------------------

func (e *Engine) drawCard() Card {
	if len(e.drawPile) == 0 {
		e.reshuffleDiscard()
	}
	if len(e.drawPile) == 0 {
		return Card{}
	}
	c := e.drawPile[len(e.drawPile)-1]
	e.drawPile = e.drawPile[:len(e.drawPile)-1]
	return c
}

func (e *Engine) reshuffleDiscard() {
	if len(e.discard) == 0 {
		return
	}
	e.drawPile = append(e.drawPile, e.discard...)
	e.discard = nil
	e.shuffle(e.drawPile)
}

// takeFromDrawPile removes the first card satisfying pred, reshuffling the
// discard pile if the draw pile is empty.
func (e *Engine) takeFromDrawPile(pred func(Card) bool) (Card, bool) {
	if len(e.drawPile) == 0 {
		e.reshuffleDiscard()
	}
	for i := len(e.drawPile) - 1; i >= 0; i-- {
		if pred(e.drawPile[i]) {
			c := e.drawPile[i]
			e.drawPile = append(e.drawPile[:i], e.drawPile[i+1:]...)
			return c, true
		}
	}
	return Card{}, false
}

func (e *Engine) orderByID(id int) *Order {
	for _, o := range e.orders {
		if o.ID == id {
			return o
		}
	}
	return nil
}

func (e *Engine) sortedMissing(o *Order) []string {
	m := o.Missing()
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
