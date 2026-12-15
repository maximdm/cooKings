# Print cards - standard poker size

Adapted copies of `cards_examples/*.svg`, sized for a standard **poker card: 63.5 x 88.9 mm (2.5 x 3.5 in)**.

- Root elements use `width="63.5mm" height="88.9mm"` with a viewBox at the poker ratio (0.714).
- Artwork is **not distorted**: the viewBox is center-cropped to the poker ratio.
  - Card fronts: `viewBox="12.93 0 802.14 1123"` (crops ~1 mm per side, like an extra trim margin).
  - `chef_card_back.svg`: `viewBox="0 8.4 828 1159.2"` (it was 828x1176, now matches the fronts).
- The original files in `cards_examples/` are untouched.

Printing notes:
- Ask the printer for a **poker-size template with 3 mm bleed**; these files are trim size.
- The ~1 mm crop per side sits inside typical bleed, so nothing important is lost.
- If you prefer a different standard (e.g. tarot 70x120 mm for more art room), regenerate from the originals - the ratio change would need padding instead of cropping, since tarot is much taller.
