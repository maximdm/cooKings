package content

import (
	"os"
	"path/filepath"
	"testing"
)

var (
	ingredientCats = map[string]bool{
		"dairy": true, "vegetables": true, "meat": true, "fish": true, "fruits": true,
		"eggs": true, "flour": true, "sugar": true, "mushrooms": true, "seafood": true,
		"rice": true, "pasta": true, "pepper_salt": true, "spices": true,
	}
	equipmentKinds = map[string]bool{
		"knife": true, "oven": true, "pan": true, "steamer": true,
		"blender": true, "food_processor": true, "grill": true, "freezer": true,
	}
	specialEffects = map[string]bool{
		"freeze": true, "swap_turn": true, "change_hands": true, "minus_one_card": true,
		"plus_one_card": true, "rotate_hourglass": true, "destroy_equipment": true,
		"throw_ingredient": true, "burn_kitchen": true,
	}
)

func projectRoot() string { return filepath.Join("..", "..") }

func load(t *testing.T, rel string) *File {
	t.Helper()
	f, err := Load(filepath.Join(projectRoot(), rel))
	if err != nil {
		t.Fatalf("load %s: %v", rel, err)
	}
	return f
}

func TestFullData(t *testing.T) {
	check(t, load(t, filepath.Join("data", "cooKINGS.full.json")), 180, 100, 60, 60)
}

func TestPlaytestData(t *testing.T) {
	check(t, load(t, filepath.Join("playtest", "cooKINGS.playtest.json")), 60, 20, 20, 20)
}

func TestExampleData(t *testing.T) {
	check(t, load(t, filepath.Join("data", "cooKINGS.example.json")), -1, -1, -1, -1)
}

// check validates one data file. Negative wants are skipped.
func check(t *testing.T, f *File, wantIngredients, wantRecipes, wantEquipment, wantSpecials int) {
	t.Helper()

	ids := map[string]bool{}
	ingCopies := map[string]int{}
	equipment, specials := 0, 0
	for _, c := range f.Cards {
		if ids[c.ID] {
			t.Errorf("duplicate card id %s", c.ID)
		}
		ids[c.ID] = true
		if c.Copies < 0 {
			t.Errorf("%s: negative copies", c.ID)
		}
		switch c.Type {
		case "ingredient":
			if !ingredientCats[c.Category] {
				t.Errorf("%s: unknown category %q", c.ID, c.Category)
			}
			ingCopies[c.Category] += c.Copies
		case "equipment":
			if !equipmentKinds[c.Kind] {
				t.Errorf("%s: unknown equipment %q", c.ID, c.Kind)
			}
			equipment += c.Copies
		case "special":
			if !specialEffects[c.Effect] {
				t.Errorf("%s: unknown effect %q", c.ID, c.Effect)
			}
			specials += c.Copies
		case "chef":
			// roles are handled by the engine rotation
		default:
			t.Errorf("%s: unknown card type %q", c.ID, c.Type)
		}
		if c.Art != "" {
			if _, err := os.Stat(filepath.Join(projectRoot(), c.Art)); err != nil {
				t.Errorf("%s: missing art %s", c.ID, c.Art)
			}
		}
	}

	totalIngredients := 0
	for _, n := range ingCopies {
		totalIngredients += n
	}
	if wantIngredients >= 0 && totalIngredients != wantIngredients {
		t.Errorf("ingredient copies = %d, want %d", totalIngredients, wantIngredients)
	}
	if wantEquipment >= 0 && equipment != wantEquipment {
		t.Errorf("equipment copies = %d, want %d", equipment, wantEquipment)
	}
	if wantSpecials >= 0 && specials != wantSpecials {
		t.Errorf("special copies = %d, want %d", specials, wantSpecials)
	}

	recipeIDs := map[string]bool{}
	facts := 0
	for _, r := range f.Recipes {
		if recipeIDs[r.ID] {
			t.Errorf("duplicate recipe id %s", r.ID)
		}
		recipeIDs[r.ID] = true
		if r.Name == "" {
			t.Errorf("%s: empty name", r.ID)
		}
		if r.Fact != "" {
			facts++
		}
		if !equipmentKinds[r.Equipment] {
			t.Errorf("%s: unknown equipment %q", r.ID, r.Equipment)
		}
		if r.EquipmentAlt != "" && !equipmentKinds[r.EquipmentAlt] {
			t.Errorf("%s: unknown alt equipment %q", r.ID, r.EquipmentAlt)
		}
		if len(r.Ingredients) == 0 {
			t.Errorf("%s: no ingredients", r.ID)
		}
		total := 0
		for cat, n := range r.Ingredients {
			if !ingredientCats[cat] {
				t.Errorf("%s: unknown ingredient %q", r.ID, cat)
			}
			if n < 1 || n > 3 {
				t.Errorf("%s: %s count %d out of range", r.ID, cat, n)
			}
			total += n
			if wantIngredients > 0 && n > ingCopies[cat] {
				t.Errorf("%s: needs %d %s but the deck has %d", r.ID, n, cat, ingCopies[cat])
			}
		}
		if total < 2 || total > 6 {
			t.Errorf("%s: %d ingredient cards, want 2-6", r.ID, total)
		}
	}
	if wantRecipes >= 0 && len(f.Recipes) != wantRecipes {
		t.Errorf("recipes = %d, want %d", len(f.Recipes), wantRecipes)
	}
	if wantRecipes > 0 && facts != len(f.Recipes) {
		t.Errorf("%d of %d recipes have a fact", facts, len(f.Recipes))
	}
}
