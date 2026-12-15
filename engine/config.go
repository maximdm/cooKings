package engine

import "time"

// Config holds the tunable numbers of the game.
type Config struct {
	ServicesPerGame  int
	OrdersPerService int
	OrderTime        time.Duration
	TurnWindow       time.Duration
	// Intermission is the pause between services (0 disables it).
	Intermission time.Duration
	TargetCoins      int
	TipCoins         int
	FixCost          int
	BuyCost          int
	// Payout is the end-of-service payout for a chef, indexed by the
	// number of delivered orders (0-3).
	Payout [4]int
	// SaboteurPerfect is paid to a saboteur after a perfect service.
	SaboteurPerfect int
	// SaboteurPerFail is paid to a saboteur for every failed order.
	SaboteurPerFail int
	VoteCook        int
	VoteSaboteur    int
	MaxOrdersOnTable int
}

// DefaultConfig is the configuration from the v2 rules.
func DefaultConfig() Config {
	return Config{
		ServicesPerGame:  5,
		OrdersPerService: 3,
		OrderTime:        90 * time.Second,
		TurnWindow:       4 * time.Second,
		Intermission:     10 * time.Second,
		TargetCoins:      20,
		TipCoins:         1,
		FixCost:          1,
		BuyCost:          2,
		Payout:           [4]int{0, 1, 2, 4},
		SaboteurPerfect:  1,
		SaboteurPerFail:  2,
		VoteCook:         1,
		VoteSaboteur:     1,
		MaxOrdersOnTable: 3,
	}
}

// HandSize is the hand size for a number of players.
func HandSize(players int) int {
	switch {
	case players <= 5:
		return 8
	case players <= 8:
		return 7
	default:
		return 5
	}
}

// SaboteurCount is how many saboteurs a table of this size has.
func SaboteurCount(players int) int {
	if players >= 8 {
		return 2
	}
	return 1
}
