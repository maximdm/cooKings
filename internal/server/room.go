package server

import (
	crand "crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"sync"
	"time"

	"cookings/engine"
	"cookings/internal/bot"
)

const (
	tickInterval = 100 * time.Millisecond
	voteTimeout  = 30 * time.Second
	feedLimit    = 14
	roomTTL      = 30 * time.Minute
)

// Seat is a player seat in a room. Human seats have a token.
type Seat struct {
	ID    int
	Name  string
	Token string
	Bot   bool
}

type sub struct {
	id   int64
	ch   chan []byte
	seat *Seat
}

// Room is one game table.
type Room struct {
	Code      string
	HostToken string
	Mode      engine.Mode
	MaxSeats  int

	cfg      engine.Config
	cards    []engine.Card
	recipes  []engine.Recipe
	rng      *rand.Rand
	botDelay time.Duration

	mu          sync.Mutex
	eng         *engine.Engine
	seats       []*Seat
	subs        map[int64]*sub
	nextSub     int64
	feed        []string
	feedCursor  int
	started     bool
	voteStart   time.Time
	finished    time.Time
	createdAt   time.Time
	onDone      func()
	seed        int64
	turnPlayer  int
	turnStarted time.Time
}

func newRoom(code, hostToken string, mode engine.Mode, seats int, cfg engine.Config, cards []engine.Card, recipes []engine.Recipe, botDelay time.Duration) *Room {
	return &Room{
		Code:       code,
		HostToken:  hostToken,
		Mode:       mode,
		MaxSeats:   seats,
		cfg:        cfg,
		cards:      cards,
		recipes:    recipes,
		rng:        rand.New(rand.NewSource(time.Now().UnixNano())),
		botDelay:   botDelay,
		seats:      make([]*Seat, seats),
		subs:       map[int64]*sub{},
		createdAt:  time.Now(),
		turnPlayer: -1,
	}
}

func newToken() string {
	b := make([]byte, 16)
	if _, err := crand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}

var (
	errStarted     = errors.New("game already started")
	errFull        = errors.New("the table is full")
	errNoSeat      = errors.New("unknown player token")
	errNotStarted  = errors.New("game not started")
	errNotYourTurn = errors.New("not your turn")
)

// Join takes a free seat.
func (r *Room) Join(name string) (*Seat, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.started {
		return nil, errStarted
	}
	for i := range r.seats {
		if r.seats[i] == nil {
			s := &Seat{ID: i, Name: name, Token: newToken()}
			r.seats[i] = s
			return s, nil
		}
	}
	return nil, errFull
}

// Start begins the game, filling empty seats with bots.
func (r *Room) Start() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.started {
		return errStarted
	}
	names := make([]string, r.MaxSeats)
	for i := range names {
		if r.seats[i] != nil {
			names[i] = r.seats[i].Name
		} else {
			names[i] = fmt.Sprintf("Bot %d", i+1)
		}
	}
	r.seed = time.Now().UnixNano()
	r.eng = engine.New(r.cfg, r.Mode, r.cards, r.recipes, names, r.seed)
	r.started = true
	return nil
}

func (r *Room) isBot(id int) bool {
	return r.seats[id] == nil || r.seats[id].Bot
}

func (r *Room) seatLocked(token string) *Seat {
	for _, s := range r.seats {
		if s != nil && s.Token == token {
			return s
		}
	}
	return nil
}

// Started reports whether the game has begun.
func (r *Room) Started() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.started
}

// SeatByToken returns the seat for a player token.
func (r *Room) SeatByToken(token string) *Seat {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.seatLocked(token)
}

func (r *Room) loop() {
	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()
	for range ticker.C {
		r.mu.Lock()
		done := (!r.started && time.Since(r.createdAt) > roomTTL) ||
			(r.started && !r.finished.IsZero() && time.Since(r.finished) > roomTTL)
		if done {
			r.mu.Unlock()
			if r.onDone != nil {
				r.onDone()
			}
			return
		}
		if r.eng != nil && !r.eng.Over() {
			r.eng.Tick(tickInterval)
			switch r.eng.Phase() {
			case engine.PhasePlaying:
				if cur := r.eng.CurrentPlayer(); cur != nil {
					if cur.ID != r.turnPlayer {
						r.turnPlayer = cur.ID
						r.turnStarted = time.Now()
					}
					// Bots think for a moment so the game runs at human pace.
					if r.isBot(cur.ID) && (r.botDelay <= 0 || time.Since(r.turnStarted) >= r.botDelay) {
						bot.Act(r.eng, r.rng)
					}
				}
			case engine.PhaseVote:
				r.voteStep()
			}
			r.collectFeed()
			r.broadcast()
		} else if r.eng != nil && r.eng.Over() && r.finished.IsZero() {
			r.finished = time.Now()
			r.collectFeed()
			r.broadcast()
		}
		r.mu.Unlock()
	}
}

func (r *Room) voteStep() {
	if r.voteStart.IsZero() {
		r.voteStart = time.Now()
	}
	players := r.eng.Players()
	if len(players) < 2 {
		return
	}
	votes := r.eng.Votes()
	for _, p := range players {
		if p.Role == engine.RoleSaboteur {
			continue
		}
		if _, ok := votes[p.ID]; ok {
			continue
		}
		if !r.isBot(p.ID) && time.Since(r.voteStart) < voteTimeout {
			continue
		}
		target := r.rng.Intn(len(players))
		for target == p.ID {
			target = (target + 1) % len(players)
		}
		_ = r.eng.ApplyVote(p.ID, target)
	}
}

// Action applies a playing action for the seat owning the token.
func (r *Room) Action(token string, a engine.Action) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.eng == nil {
		return errNotStarted
	}
	seat := r.seatLocked(token)
	if seat == nil {
		return errNoSeat
	}
	if r.eng.Phase() != engine.PhasePlaying {
		return engine.ErrNotNow
	}
	cur := r.eng.CurrentPlayer()
	if cur == nil || cur.ID != seat.ID {
		return errNotYourTurn
	}
	return r.eng.Apply(a)
}

// Vote records a vote for the seat owning the token.
func (r *Room) Vote(token string, target int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.eng == nil {
		return errNotStarted
	}
	seat := r.seatLocked(token)
	if seat == nil {
		return errNoSeat
	}
	return r.eng.ApplyVote(seat.ID, target)
}

// Subscribe registers an SSE listener. seat may be nil (table screen).
func (r *Room) Subscribe(seat *Seat) (chan []byte, func()) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextSub++
	s := &sub{id: r.nextSub, ch: make(chan []byte, 16), seat: seat}
	r.subs[s.id] = s
	if b, err := jsonMarshal(r.viewLocked(seat)); err == nil {
		s.ch <- b
	}
	cancel := func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		if _, ok := r.subs[s.id]; ok {
			delete(r.subs, s.id)
			close(s.ch)
		}
	}
	return s.ch, cancel
}

func (r *Room) broadcast() {
	for _, s := range r.subs {
		b, err := jsonMarshal(r.viewLocked(s.seat))
		if err != nil {
			continue
		}
		select {
		case s.ch <- b:
		default: // slow client: drop this update
		}
	}
}

func (r *Room) collectFeed() {
	events := r.eng.Events()
	for ; r.feedCursor < len(events); r.feedCursor++ {
		if line := r.formatEvent(events[r.feedCursor]); line != "" {
			r.feed = append(r.feed, line)
		}
	}
	if len(r.feed) > feedLimit {
		r.feed = r.feed[len(r.feed)-feedLimit:]
	}
}

func (r *Room) formatEvent(ev engine.Event) string {
	name := func(id int) string {
		if id >= 0 && id < len(r.eng.Players()) {
			return r.eng.Players()[id].Name
		}
		return "?"
	}
	switch ev.Type {
	case "service":
		// Detail contains secret roles - only show the service line.
		if i := strings.Index(ev.Detail, " - "); i >= 0 {
			return strings.ToUpper(ev.Detail[:i])
		}
		return ev.Detail
	case "order":
		return fmt.Sprintf("New order: %s", ev.Detail)
	case "ingredient":
		return fmt.Sprintf("%s added %s", name(ev.Player), ev.Detail)
	case "burn":
		return fmt.Sprintf("%s placed a wrong %s - the dish is burning!", name(ev.Player), ev.Detail)
	case "fix":
		return fmt.Sprintf("%s fixed the dish (%s)", name(ev.Player), ev.Detail)
	case "equipment":
		return fmt.Sprintf("%s plated order #%d: %s", name(ev.Player), ev.Order, ev.Detail)
	case "delivered":
		return fmt.Sprintf("Order #%d delivered!", ev.Order)
	case "failed":
		return fmt.Sprintf("Order #%d failed (%s)", ev.Order, ev.Detail)
	case "payout":
		if strings.HasPrefix(ev.Detail, "chef") {
			return fmt.Sprintf("%s: chef payout %s", name(ev.Player), ev.Detail[5:])
		}
		return fmt.Sprintf("%s: %s", name(ev.Player), ev.Detail)
	case "vote-open":
		return "VOTE: who is the saboteur?"
	case "vote":
		return fmt.Sprintf("%s votes for %s", name(ev.Player), ev.Detail)
	case "vote-result":
		return "Vote result - " + ev.Detail
	case "vote-pay":
		return fmt.Sprintf("%s gains %s from the vote", name(ev.Player), ev.Detail)
	case "reveal":
		return fmt.Sprintf("%s was %s", name(ev.Player), ev.Detail)
	case "out":
		return fmt.Sprintf("%s is out for this service", name(ev.Player))
	case "special":
		return fmt.Sprintf("%s played %s", name(ev.Player), ev.Detail)
	case "buy":
		return fmt.Sprintf("%s bought a missing %s", name(ev.Player), ev.Detail)
	case "tie":
		return "Tie - extra service!"
	case "game-over":
		return fmt.Sprintf("GAME OVER - %s wins!", ev.Detail)
	default:
		return ""
	}
}
