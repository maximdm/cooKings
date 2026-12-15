// Command printcards generates a print-and-play HTML sheet document for
// cooKINGS: card fronts followed by mirrored card backs for duplex printing.
//
//	go run ./cmd/printcards
//	go run ./cmd/printcards -data data/cooKINGS.playtest.json -out print/playtest-print.html
//
// Print A4, 100% scale, double-sided "flip on long edge", then cut along the
// dashed outlines. The output references the SVG art folders, so keep it
// inside the project.
package main

import (
	"flag"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"cookings/internal/content"
)

type face struct {
	back string // "common" or "order"
	body string
}

func main() {
	dataPath := flag.String("data", "data/cooKINGS.full.json", "game data file")
	outPath := flag.String("out", "print/cookings-print.html", "output HTML file")
	templates := flag.String("templates", "card_templates", "folder with the card back SVGs")
	flag.Parse()

	f, err := content.Load(*dataPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "load data:", err)
		os.Exit(1)
	}

	root, _ := os.Getwd()
	outAbs, _ := filepath.Abs(*outPath)
	prefix, err := filepath.Rel(filepath.Dir(outAbs), root)
	if err != nil {
		prefix = ".."
	}
	prefix = filepath.ToSlash(prefix)
	if prefix == "." {
		prefix = ""
	} else {
		prefix += "/"
	}

	backs := map[string]string{}
	for _, name := range []string{"common", "order"} {
		raw, err := os.ReadFile(filepath.Join(*templates, "back_"+name+".svg"))
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: back_%s.svg not found in %s\n", name, *templates)
			continue
		}
		svg := string(raw)
		svg = strings.Replace(svg, "<svg ", `<svg preserveAspectRatio="xMidYMid slice" `, 1)
		backs[name] = svg
	}

	ingArt := map[string]string{}
	eqArt := map[string]string{}
	spArt := map[string]string{}
	for _, c := range f.Cards {
		switch c.Type {
		case "ingredient":
			ingArt[c.Category] = c.Art
		case "equipment":
			eqArt[c.Kind] = c.Art
		case "special":
			spArt[c.Effect] = c.Art
		}
	}

	var faces []face
	for _, r := range f.Recipes {
		faces = append(faces, orderFace(r, ingArt, eqArt, prefix))
	}
	for _, c := range f.Cards {
		switch c.Type {
		case "ingredient", "equipment", "special":
			for i := 0; i < c.Copies; i++ {
				faces = append(faces, cardFace(c, spArt, prefix))
			}
		}
	}

	var b strings.Builder
	b.WriteString("<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\">")
	b.WriteString("<title>cooKINGS - print &amp; play</title><style>")
	b.WriteString(css)
	b.WriteString("</style></head><body>")
	b.WriteString(instructions(len(f.Recipes), len(faces)))

	const perSheet = 9
	for i := 0; i < len(faces); i += perSheet {
		end := i + perSheet
		if end > len(faces) {
			end = len(faces)
		}
		page := faces[i:end]

		b.WriteString(`<div class="sheet">`)
		for _, fc := range page {
			b.WriteString(fc.body)
		}
		b.WriteString(`</div>`)

		// The back sheet is the front sheet rotated 180 degrees, so the
		// slots are mirrored (for duplex printing flipped on the long edge).
		b.WriteString(`<div class="sheet">`)
		for slot := 0; slot < perSheet; slot++ {
			j := perSheet - 1 - slot
			if j < len(page) {
				if svg, ok := backs[page[j].back]; ok {
					b.WriteString(`<div class="card back">` + svg + `</div>`)
					continue
				}
			}
			b.WriteString(`<div class="card empty"></div>`)
		}
		b.WriteString(`</div>`)
	}
	b.WriteString("</body></html>")

	if err := os.MkdirAll(filepath.Dir(outAbs), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "mkdir:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(outAbs, []byte(b.String()), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "write:", err)
		os.Exit(1)
	}
	fmt.Printf("wrote %s: %d cards, %d sheets (fronts + backs)\n", *outPath, len(faces), (len(faces)+perSheet-1)/perSheet)
}

func encPath(p string) string {
	return strings.ReplaceAll(filepath.ToSlash(p), " ", "%20")
}

func img(prefix, art string) string {
	if art == "" {
		return ""
	}
	return fmt.Sprintf(`<img src="%s%s" alt="">`, prefix, encPath(art))
}

func label(s string) string {
	return html.EscapeString(strings.ReplaceAll(s, "_", " "))
}

func cardFace(c content.Card, spArt map[string]string, prefix string) face {
	title, cls := "INGREDIENT", "ing"
	art := c.Art
	switch c.Type {
	case "equipment":
		title, cls = "EQUIPMENT", "eq"
	case "special":
		title, cls = "SPECIAL", "sp"
		art = spArt[c.Effect]
	}
	return face{
		back: "common",
		body: fmt.Sprintf(`<div class="card %s"><div class="band">%s</div><div class="art">%s</div><div class="label">%s</div></div>`,
			cls, title, img(prefix, art), label(c.Name)),
	}
}

func orderFace(r content.Recipe, ingArt, eqArt map[string]string, prefix string) face {
	cats := make([]string, 0, len(r.Ingredients))
	for c := range r.Ingredients {
		cats = append(cats, c)
	}
	sort.Strings(cats)

	var reqs strings.Builder
	for _, cat := range cats {
		fmt.Fprintf(&reqs, `<span class="req">%s%s x%d</span>`, img(prefix, ingArt[cat]), label(cat), r.Ingredients[cat])
	}
	eq := img(prefix, eqArt[r.Equipment]) + label(r.Equipment)
	if r.EquipmentAlt != "" {
		eq += " / " + img(prefix, eqArt[r.EquipmentAlt]) + label(r.EquipmentAlt)
	}
	t := r.TimeSeconds
	if t <= 0 {
		t = 90
	}
	return face{
		back: "order",
		body: fmt.Sprintf(`<div class="card ord"><div class="band">ORDER</div><div class="dish">%s</div><div class="fact">%s</div><div class="reqs">%s</div><div class="eqs">%s</div><div class="time">%ds</div></div>`,
			html.EscapeString(r.Name), html.EscapeString(r.Fact), reqs.String(), eq, t),
	}
}

func instructions(recipes, cards int) string {
	return fmt.Sprintf(`<div class="instructions noprint">
<h1>cooKINGS - print &amp; play</h1>
<p>%d cards and %d order cards. Every front is followed by its back sheet.</p>
<ol>
<li>Print on A4 at <b>100%% scale</b> (do not "fit to page").</li>
<li>Print <b>double-sided</b>, flipping on the <b>long edge</b>.</li>
<li>Cut along the dashed outlines - each card is a standard poker card (63.5 x 88.9 mm).</li>
<li>Keep this file inside the project folder: the card art is loaded from the SVG folders next to it.</li>
</ol>
<p class="muted">Tip: for a small playtest kit use <code>-data playtest/cooKINGS.playtest.json</code>.</p>
</div>`, cards, recipes)
}

const css = `
@page { size: A4 portrait; margin: 6mm; }
* { box-sizing: border-box; }
body { margin: 0; font-family: 'Martina', 'Segoe UI', sans-serif; background: #e6e2da; color: #222; }
.instructions { max-width: 180mm; margin: 6mm auto; background: #fff; border-radius: 3mm; padding: 4mm 7mm; font-size: 10pt; }
.instructions h1 { margin: 0 0 2mm; font-size: 18pt; }
.instructions .muted { color: #777; }
.sheet { display: grid; grid-template-columns: repeat(3, 63.5mm); grid-auto-rows: 88.9mm; gap: 3mm; justify-content: center; margin: 4mm auto; }
.card { width: 63.5mm; height: 88.9mm; border-radius: 3mm; overflow: hidden; position: relative; background: #fff; box-shadow: 0 0 0 .2mm #999; }
.card.empty { box-shadow: none; background: transparent; }
.card.back { padding: 0; }
.card.back svg { width: 100%; height: 100%; display: block; }
.card .band { padding: 4mm 2mm; text-align: center; font-weight: 800; font-size: 8pt; letter-spacing: .12em; color: #fff; }
.card.ing { background: #75D0FF; }
.card.ing .band { background: #3176CA; }
.card.eq { background: #3176CA; }
.card.eq .band { background: #0F3A63; color: #75D0FF; }
.card.sp { background: #C9B6F0; }
.card.sp .band { background: #7A5FB0; }
.card .art { display: flex; align-items: center; justify-content: center; height: 50mm; }
.card .art img { width: 32mm; height: 32mm; }
.card .label { background: #fff; margin: 0 6mm; padding: 2mm; text-align: center; font-weight: 800; font-size: 10pt; color: #3176CA; border-radius: 2mm; }
.card.ord { background: #F4EFE4; }
.card.ord .band { background: #3176CA; }
.card .dish { font-size: 15pt; font-weight: 800; text-align: center; padding: 2mm 4mm 0; text-transform: uppercase; line-height: 1.05; }
.card .fact { font-size: 7pt; font-style: italic; padding: 1.5mm 4mm; color: #5c5344; line-height: 1.25; }
.card .reqs { padding: 0 4mm; font-size: 8pt; }
.card .req { display: inline-flex; align-items: center; gap: 1mm; margin: 0 1.5mm 1mm 0; background: #fff; border-radius: 3mm; padding: .5mm 1.5mm; border: .2mm solid #D8CFBC; }
.card .req img { width: 4mm; height: 4mm; }
.card .eqs { padding: 1mm 4mm; font-size: 8pt; }
.card .eqs img { width: 5mm; height: 5mm; vertical-align: middle; margin-right: .5mm; }
.card .time { position: absolute; right: 3mm; bottom: 3mm; background: #3176CA; color: #fff; border-radius: 4mm; padding: 1mm 3mm; font-weight: 800; font-size: 9pt; }
@media print {
  body { background: none; }
  .noprint { display: none !important; }
  .sheet { page-break-after: always; margin: 0; }
  .card { box-shadow: none; outline: .2mm dashed #bbb; }
  .card.empty { outline: none; }
}
`
