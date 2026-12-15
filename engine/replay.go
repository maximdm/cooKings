package engine

import (
	"fmt"
	"time"
)

// LogEntry is one recorded player input of a game.
type LogEntry struct {
	At     time.Duration `json:"at"`
	Kind   string        `json:"kind"` // "action" or "vote"
	Player int           `json:"player"`
	Action Action        `json:"action,omitempty"`
	Voter  int           `json:"voter,omitempty"`
	Target int           `json:"target,omitempty"`
}

// Log returns the recorded inputs of the game.
func (e *Engine) Log() []LogEntry {
	return append([]LogEntry{}, e.log...)
}

// Replay recreates a game from its seed and recorded input log. The returned
// engine is in the state after the last logged input.
func Replay(cfg Config, mode Mode, cards []Card, recipes []Recipe, names []string, seed int64, log []LogEntry) (*Engine, error) {
	e := New(cfg, mode, cards, recipes, names, seed)
	for i, entry := range log {
		if entry.At > e.Now() {
			e.Tick(entry.At - e.Now())
		}
		var err error
		switch entry.Kind {
		case "action":
			err = e.Apply(entry.Action)
		case "vote":
			err = e.ApplyVote(entry.Voter, entry.Target)
		default:
			err = fmt.Errorf("unknown entry kind %q", entry.Kind)
		}
		if err != nil {
			return e, fmt.Errorf("replay entry %d: %w", i, err)
		}
	}
	return e, nil
}
