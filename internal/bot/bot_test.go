package bot

import (
	"fmt"
	"math/rand"
	"testing"

	"cookings/engine"
)

func newSim(players int, seed int64) *engine.Engine {
	cats := []string{"dairy", "vegetables", "meat", "fish", "fruits", "eggs", "flour", "sugar", "mushrooms", "seafood", "rice", "pasta", "pepper_salt", "spices"}
	tools := []string{"knife", "oven", "pan", "steamer", "blender", "food_processor", "grill", "freezer"}

	var cards []engine.Card
	for _, cat := range cats {
		for i := 0; i < 10; i++ {
			cards = append(cards, engine.Card{ID: cat, Kind: engine.Ingredient, Category: cat})
		}
	}
	for _, tool := range tools {
		for i := 0; i < 6; i++ {
			cards = append(cards, engine.Card{ID: tool, Kind: engine.Equipment, Tool: tool})
		}
	}
	for _, effect := range []string{"freeze", "swap_turn", "change_hands", "minus_one_card", "plus_one_card", "rotate_hourglass", "destroy_equipment", "throw_ingredient", "burn_kitchen"} {
		for i := 0; i < 4; i++ {
			cards = append(cards, engine.Card{ID: effect, Kind: engine.Special, Effect: effect})
		}
	}

	var recipes []engine.Recipe
	for i := 0; i < 40; i++ {
		ing := map[string]int{cats[i%len(cats)]: 1, cats[(i+3)%len(cats)]: 1}
		if i%5 == 0 {
			ing[cats[(i+7)%len(cats)]] = 1
		}
		recipes = append(recipes, engine.Recipe{
			ID:          fmt.Sprintf("r%d", i),
			Name:        fmt.Sprintf("Dish %d", i),
			Ingredients: ing,
			Equipment:   tools[i%len(tools)],
		})
	}

	names := make([]string, players)
	for i := range names {
		names[i] = fmt.Sprintf("P%d", i)
	}
	return engine.New(engine.DefaultConfig(), engine.ModeMystery, cards, recipes, names, seed)
}

func TestTenPlayerGamesComplete(t *testing.T) {
	for seed := int64(1); seed <= 10; seed++ {
		e := newSim(10, seed)
		rng := rand.New(rand.NewSource(seed))
		PlayGame(e, rng)
		if !e.Over() {
			t.Fatalf("seed %d: game did not finish", seed)
		}
		if e.Winner() < 0 {
			t.Fatalf("seed %d: no winner", seed)
		}
		for _, p := range e.Players() {
			if p.Coins < 0 {
				t.Fatalf("seed %d: player %d has negative coins", seed, p.ID)
			}
		}
	}
}

func TestSmallGamesComplete(t *testing.T) {
	for _, players := range []int{3, 5, 8} {
		for seed := int64(1); seed <= 5; seed++ {
			e := newSim(players, seed)
			rng := rand.New(rand.NewSource(seed))
			PlayGame(e, rng)
			if !e.Over() {
				t.Fatalf("%d players seed %d: game did not finish", players, seed)
			}
		}
	}
}
