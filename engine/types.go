// Package engine is the headless, deterministic rules engine for cooKINGS.
// It performs no I/O: callers provide cards, recipes and player names.
package engine

import "time"

// CardKind is the kind of a playable card.
type CardKind int

const (
	Ingredient CardKind = iota
	Equipment
	Special
)

// Card is a playable card.
type Card struct {
	ID       string
	Kind     CardKind
	Name     string
	Category string // ingredient category
	Tool     string // equipment kind
	Effect   string // special effect
}

// Recipe is an order card.
type Recipe struct {
	ID          string
	Name        string
	Cuisine     string
	Fact        string
	Ingredients map[string]int
	Equipment   string
	// EquipmentAlt is a second acceptable tool (optional).
	EquipmentAlt string
	TimeSeconds  int
}

// Role is a chef role.
type Role int

const (
	RoleKing Role = iota
	RoleSaboteur
)

func (r Role) String() string {
	if r == RoleSaboteur {
		return "saboteur"
	}
	return "king"
}

// Mode is the game mode.
type Mode int

const (
	ModeMystery Mode = iota
	ModeMischief
)

// Phase is a game phase.
type Phase int

const (
	PhasePlaying Phase = iota
	PhaseIntermission
	PhaseVote
	PhaseGameOver
)

// Player is a seat at the table.
type Player struct {
	ID     int
	Name   string
	Hand   []Card
	Coins  int
	Role   Role
	Out    bool
	Misses int
}

// Burn marks a wrong ingredient on an order. By is the player who placed it.
type Burn struct {
	By   int
	Card Card
	Turn int
}

// Order is an active order on the table.
type Order struct {
	ID       int
	Recipe   Recipe
	Placed   []Card
	Equip    *Card
	TimeLeft time.Duration
	Frozen   bool
	Burn     *Burn
	Bought   bool
}

// Count returns how many placed ingredient cards of a category are on the order.
func (o *Order) Count(category string) int {
	n := 0
	for _, c := range o.Placed {
		if c.Category == category {
			n++
		}
	}
	return n
}

// Missing returns the categories still needed and how many of each.
func (o *Order) Missing() map[string]int {
	m := map[string]int{}
	for cat, need := range o.Recipe.Ingredients {
		if left := need - o.Count(cat); left > 0 {
			m[cat] = left
		}
	}
	return m
}

// IngredientsComplete reports whether every required ingredient is placed.
func (o *Order) IngredientsComplete() bool {
	return len(o.Missing()) == 0
}

// Event is one entry of the game log.
type Event struct {
	At     time.Duration
	Type   string
	Player int
	Order  int
	Detail string
}
