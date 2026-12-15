// Package web embeds the cooKINGS web client.
package web

import "embed"

//go:embed *.html *.css *.js *.svg
var FS embed.FS
