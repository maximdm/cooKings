# cooKINGS

A real-time cooking card game for 3-10 players - 90 seconds per dish, hidden
saboteur chefs, and coins. Ships as a **digital game** (phones as controllers,
optional table screen) and a **printable card game**.

> The royal kitchen never sleeps. The King insists on dinner at sunset, and
> his hourglass insists on ninety seconds per dish. One of you, according to
> palace rumor, would rather dinner never happened at all.

## Play

```sh
go run ./cmd/server
```

Then open <http://localhost:8080>:

- **Quick play with bots** - play a full game alone, right now.
- **Create room** - the table screen shows a QR code; phones join at
  `/room/{code}` (no app download).
- On a LAN, open the table page through your computer's LAN IP so phones can
  reach it.

## What's inside

| Path | What it is |
|---|---|
| `cooKINGS rules v2.md` | The ruleset (source of truth) |
| `data/` | Card + recipe data and its JSON Schema |
| `engine/` | Headless, deterministic Go rules engine |
| `internal/server/`, `cmd/server/` | HTTP server: rooms, QR join, live state |
| `web/` | Embedded web client (phone controller + table screen) |
| `playtest/` | Paper playtest kit (deck list, printable order cards, tally sheet) |
| `cards_examples/`, `card_templates/`, `cards_print/` | Card art, templates, print-size cards |
| `story.md` | The legend of the toucan chef |

## Develop

```sh
go vet ./...
go test ./...
go run ./cmd/simulate -players 10 -games 20   # bot simulation
```

Regenerate the printable order cards:

```sh
powershell -File playtest/tools/generate-order-cards.ps1
```

See `PLAN.md`, `MILESTONES.md` and `AGENTS.md` for the roadmap and
conventions.

## License

MIT - see `LICENSE`.
