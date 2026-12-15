// Package content loads cooKINGS game data from JSON files.
package content

import (
	"encoding/json"
	"os"

	"cookings/engine"
)

// Card is a card entry of the data file.
type Card struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Name     string `json:"name"`
	Category string `json:"category"`
	Kind     string `json:"kind"`
	Effect   string `json:"effect"`
	Copies   int    `json:"copies"`
	Art      string `json:"art"`
}

// Recipe is an order card of the data file.
type Recipe struct {
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	Cuisine      string         `json:"cuisine"`
	Fact         string         `json:"fact"`
	Ingredients  map[string]int `json:"ingredients"`
	Equipment    string         `json:"equipment"`
	EquipmentAlt string         `json:"equipmentAlt"`
	TimeSeconds  int            `json:"timeSeconds"`
	Difficulty   string         `json:"difficulty"`
}

// File is a cooKINGS data document.
type File struct {
	Version string   `json:"version"`
	Cards   []Card   `json:"cards"`
	Recipes []Recipe `json:"recipes"`
}

// Load reads and parses a data file.
func Load(path string) (*File, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var f File
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, err
	}
	return &f, nil
}

// PlayableCards expands the card entries into engine cards. Chef cards are
// skipped: roles are handled by the engine's rotation.
func (f *File) PlayableCards() []engine.Card {
	var cards []engine.Card
	for _, c := range f.Cards {
		var kind engine.CardKind
		switch c.Type {
		case "ingredient":
			kind = engine.Ingredient
		case "equipment":
			kind = engine.Equipment
		case "special":
			kind = engine.Special
		default:
			continue
		}
		for i := 0; i < c.Copies; i++ {
			cards = append(cards, engine.Card{
				ID: c.ID, Kind: kind, Name: c.Name,
				Category: c.Category, Tool: c.Kind, Effect: c.Effect,
			})
		}
	}
	return cards
}

// EngineRecipes converts the recipes into engine recipes.
func (f *File) EngineRecipes() []engine.Recipe {
	recipes := make([]engine.Recipe, 0, len(f.Recipes))
	for _, r := range f.Recipes {
		recipes = append(recipes, engine.Recipe{
			ID: r.ID, Name: r.Name, Cuisine: r.Cuisine, Fact: r.Fact,
			Ingredients: r.Ingredients, Equipment: r.Equipment, EquipmentAlt: r.EquipmentAlt,
			TimeSeconds: r.TimeSeconds,
		})
	}
	return recipes
}
