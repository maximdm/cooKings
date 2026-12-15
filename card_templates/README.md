# Card templates

Front and back templates for every cooKINGS card type, drawn at the same
canvas as the originals in `cards_examples/` (828 x 1123 units, rounded card
with a dark trim line). They are starting layouts for Affinity Designer:
replace the placeholder text and the dashed "ART HERE" circles with real art.

| File | Use |
|---|---|
| `front_ingredient.svg` | Ingredient cards (light blue) |
| `front_equipment.svg` | Equipment cards (deep blue) |
| `front_special.svg` | Special cards (purple) |
| `front_order.svg` | Order cards - dish name, fact, ingredient slots, equipment, 90 s |
| `front_chef.svg` | Chef cards (red and gold) |
| `back_common.svg` | Back for ingredient / equipment / special |
| `back_order.svg` | Back for order cards |
| `back_chef.svg` | Back for chef cards |

## Design language

- **Deep blue** `#3176CA` and **light blue** `#75D0FF` - the kitchen colors.
- **Cream** `#F4EFE4` for order cards, **red** `#CA3131` + **gold** `#F5B942`
  for chef cards, **purple** `#7A5FB0` for specials.
- **Martina** is the display font (`font-family="Martina, 'Segoe UI', sans-serif"`).
  It is referenced by name, not embedded - install it on the machine that
  renders the cards, or the text falls back.
- Placeholder text is in caps and gray so it is easy to spot and replace.

## Printing

- These are trim-size designs. For print, add 3 mm bleed or use a printer
  template that accepts trim size.
- For a standard poker card (63.5 x 88.9 mm), the canvas is 3% wider than
  poker - see `cards_print/README.md` for the crop used on the existing art.
- The dark outer line is the trim edge - keep important content inside the
  inner blue frame.

## Editing tips

- Each file is plain SVG: text elements are real text (editable in Affinity),
  circles with `stroke-dasharray` are the art slots.
- To make a new variant, copy a front and change the palette at the top of the
  file (the first four fills).
