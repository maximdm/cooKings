// Package assets embeds the cooKINGS SVG art so the server ships as a single binary.
package assets

import "embed"

//go:embed "ingredient cards" "equipment cards" "special cards" "chefs" "backgrounds" "hourglasses"
var FS embed.FS
