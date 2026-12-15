# Game data

Shared card and recipe data for the digital game, the print edition and the rules engine.

- `cooKINGS.schema.json` - JSON Schema (draft 2020-12) for the data file.
- `cooKINGS.example.json` - a small valid example.
- `cooKINGS.full.json` - the complete game data: 180 ingredients, 60 equipment, 60 specials, 10 chefs and 100 recipes.

## Format

```json
{
  "version": "2.0.0",
  "cards": [ ... ],
  "recipes": [ ... ]
}
```

### Cards

Every card has an `id`, `type`, `name`, optional `copies` and optional `art`
(path to the SVG). `type` decides the rest:

| type | extra fields |
|---|---|
| `ingredient` | `category` (one of 14) |
| `equipment` | `kind` (one of 8), `value` (1 or 2, reserved) |
| `special` | `effect` (one of 9) |
| `chef` | `role`: `king` or `saboteur` |

IDs: `CK-ING-###`, `CK-EQP-###`, `CK-SPC-###`, `CK-CHF-###`.

### Recipes

```json
{
  "id": "CK-ORD-001",
  "name": "Sushi",
  "cuisine": "Japan",
  "fact": "Sushi began as a way to preserve fish in fermented rice.",
  "ingredients": { "rice": 2, "seafood": 1 },
  "equipment": "knife",
  "timeSeconds": 90,
  "difficulty": "medium"
}
```

- `ingredients` maps a category to how many cards are needed (1-3 each).
- `equipment` is the matching tool - the tip-paying closer.
- `equipmentAlt` is an optional second acceptable tool (keeps one tool from
  dominating the deck).
- `fact` is the quirky trivia printed on the order card (optional in data,
  recommended on every recipe).
- `timeSeconds` defaults to 90.
- `difficulty` is `easy`, `medium` or `hard` (use the total ingredient count:
  2-3 easy, 4 medium, 5+ hard).

## Conventions

- Ingredient counts across the deck must total 180 (see the rules, section 2).
- Recipe ingredient totals should stay between 2 and 6 cards.
- A recipe is only deliverable with its equipment as the last card.
