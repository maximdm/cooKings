# PLAN.md - cooKINGS

## Vision

A 30-minute, 3-10 player real-time cooking game with hidden-role bluffing.
One product, two editions:

- **Digital**: phones as controllers (join by QR), optional shared table screen.
- **Print**: standalone card game with coins and hourglasses.

## Architecture (digital)

```
┌──────────────────────────────┐
│  Table screen (optional)     │  Kaiju app (desktop/Android tablet)
│  orders, timers, QR, audio   │  or a plain web page for the MVP
└──────────────┬───────────────┘
               │ WebSocket
┌──────────────▼───────────────┐
│  Go server (authoritative)   │  rooms, turns, timers, decks,
│  net/http + WebSocket        │  scoring, votes, role rotation
└──────────────┬───────────────┘
               │ WebSocket / HTTP
┌──────────────▼───────────────┐
│  Mobile web client           │  QR → /join?room=XYZ
│  private hand, chef, vote    │  iOS + Android browser
└──────────────────────────────┘
```

Why: phones must be web (no download, works on iPhone), and the server must
own every timer and secret. Kaiju cannot run on phones as a web page - it is a
native Vulkan engine - so it is limited to the table screen.

## Workstreams

### 1. Rules engine (Go, pure)

- Deterministic state machine, no I/O: `SetupGame`, `StartService`,
  `PlayCard`, `ResolveOrder`, `Vote`, `EndService`.
- Seeded RNG for shuffles and deals (replayable games from a seed + event log).
- Every rule in `cooKINGS rules v2.md` covered by unit tests.
- Shared by the server and any future local/solo mode.

### 2. Game data

- `data/cooKINGS.schema.json` is the contract.
- Go types generated or hand-written from the schema; load and validate at
  server start.
- Content: 180 ingredients, 60 equipment, 60 specials, 100 recipes, 10 chefs.
- Art assets are the existing SVGs (rendered in the browser; rasterized for
  Kaiju).

### 3. Server

- Room lifecycle: create → QR → join (3-10 seats) → 5 services → results.
- WebSocket protocol with server timestamps; 4-second turn window, 90-second
  order timers.
- Reconnect-safe: a dropped phone can rejoin its seat.
- QR join tokens: short-lived, signed, one per seat.

### 4. Mobile web client

- Mobile-first: large tap targets, no install, works offline-ish on flaky Wi-Fi.
- Screens: join, hand, chef reveal, vote, coins.
- Accessibility: icon-first (the game targets 6+ in Mischief mode).

### 5. Table screen

- MVP: a web page (order cards, timers, QR, sound).
- Later: Kaiju client for the full kitchen animation, particles and audio.

### 6. Print edition

- Poker-size cards from `cards_print/`.
- Deck list derived from the same JSON data.
- Tally sheet, coins (1 and 5), 3 x 90-second hourglasses, rulebook.

## Phases

1. **Lock the rules** - playtest v2 on paper, tune coin target, tip, timer.
2. **Headless engine** - Go rules engine + tests.
3. **Digital MVP** - server + phone web client + QR join.
4. **Table screen** - web first, Kaiju later.
5. **Print & play** - deck list, rules booklet, components.
6. **Balance & beta** - hosted playtests, telemetry on game length.

## Risks

- **Rules are untested** - every number (8-coin target, 1-coin tip, 90 s) is a
  hypothesis. Playtest before building deep.
- **Kaiju is young** - the editor is a work in progress; keep the table screen
  replaceable (the web page must work).
- **Real-time + hidden roles is busy** - keep the phone UI minimal.
- **IP** - recipe names are generic dishes; card art is original.

## Success criteria

- A full 5-service game completes in under 35 minutes with 5-10 players.
- A new player can join via QR and play within 2 minutes.
- The print edition is playable with no app.
