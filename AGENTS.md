# AGENTS.md

Instructions for AI agents working on the cooKINGS project.

## Project

cooKINGS is a real-time cooking card game for 3-10 players - hidden-role
bluffing, a 90-second clock per order, and coins. It ships as a digital game
(phones as controllers + optional table screen) and a printable edition.

## Read first

1. `cooKINGS rules v2.md` - the current rules. This is the source of truth.
2. `data/cooKINGS.schema.json` + `data/README.md` - card and recipe data format.
3. `PLAN.md` - technical direction and phases.
4. `MILESTONES.md` - what is being built next.

`cooKINGS concepts.md` is the original v1 sketch - it is history, not the spec.

## Repository layout

| Path | What it is |
|---|---|
| `cooKINGS rules v2.md` | Current ruleset |
| `cooKINGS concepts.md` | Original concept sketch (v1, outdated) |
| `data/` | JSON Schema, example data, data README |
| `engine/` | Headless Go rules engine (pure, deterministic, no I/O) |
| `internal/bot/` | Heuristic bot players used by the simulation and tests |
| `internal/content/` | JSON game-data loader |
| `internal/server/` | HTTP server: rooms, QR join, server-authoritative game loop |
| `cmd/simulate/` | CLI that plays bot games from a data file |
| `cmd/server/` | CLI that hosts the digital game |
| `web/` | Embedded web client (phone controller + table screen) |
| `cards_examples/` | Original card SVGs (source art - do not edit) |
| `cards_print/` | Print-adapted copies (poker size 63.5 x 88.9 mm) |
| `backgrounds/`, `chefs/`, `equipment cards/`, `hourglasses/`, `ingredient cards/`, `special cards/` | SVG art assets |

## Tech direction

- **Go** for the rules engine and the authoritative server.
- **Mobile web app** for phones (join by QR, no download) - iOS and Android.
- **Kaiju Engine** (github.com/KaijuEngine/kaiju) only for the optional table
  screen. It deploys to Windows, Linux, macOS and Android - it has **no web
  export and no iOS**, so it can never be the phone client.

## Conventions

- Keep `cooKINGS rules v2.md` and the game data in sync with any rules change.
  If you change a rule, update the doc in the same change.
- Card IDs use `CK-<TYPE>-<NNN>`: `ING`, `EQP`, `SPC`, `CHF`, `ORD`.
- Validate data files against the schema before committing.
- Coins and scores are integers - never floats.
- Timers and turn windows are **server-authoritative**. Never trust a client
  clock.
- Do not edit the original SVGs in `cards_examples/`. Put derived art in a new
  folder (e.g. `cards_print/`).
- Game content (cards, recipes) lives in JSON data - do not hard-code cards in
  Go.
- Write tests for every rule: turn window, burn warning, equipment closer,
  vote, role rotation, coin payouts.

## Commands

```
go vet ./...
go test ./...
go run ./cmd/simulate -players 10 -games 20
go run ./cmd/simulate -players 4 -data data/cooKINGS.playtest.json -v
go run ./cmd/server
```

The Go module is `cookings` (Go 1.26+). One external dependency:
`github.com/skip2/go-qrcode` for QR generation.

The server serves the web client at `/`: open `/` to host, `/table/{code}` for the
table screen and `/room/{code}` for phones. On a LAN, open the table page through
the computer's LAN IP so phones can join.

## Guardrails

- The rules are a playtest draft: prefer configuration over hard-coded numbers
  (coin target, tip value, timer, hand sizes).
- Keep the print edition playable without the app - no rule may require a
  phone.
- Ask before changing game design decisions; implement what the rules say.
