# MILESTONES.md - cooKINGS

Each milestone has deliverables and an exit criterion. Order matters: rules
before code, engine before network, web before Kaiju.

## M0 - Rules v2 locked

**Status: in progress**

- [x] Rules v2 written (`cooKINGS rules v2.md`)
- [x] Card/recipe schema + example data
- [x] Print-size card adaptation (poker 63.5 x 88.9 mm)
- [ ] 2 paper playtests with 4-5 players
- [ ] Coin target / tip / timer tuned

**Exit**: a full game played on paper in under 40 minutes and everyone wants
another one.

## M1 - Paper playtest kit

- Deck list for a minimal kit (60 ingredients, 20 equipment, 20 specials,
  20 orders, 10 chefs).
- Tally sheet and vote cards.
- Quick-reference card (turn flow, burn warning, coin payouts).

**Exit**: the kit is printable from this repo and playable without the app.

## M2 - Headless Go rules engine

**Status: done**

- [x] Go module (`cookings`), pure rules package, no I/O
- [x] Deterministic seeded shuffles; event log
- [x] Unit tests: turn window, burn warning, equipment closer, tip, vote,
      role rotation, coin payouts, kitchen closed
- [x] 10-player bot simulation runs to completion (`cmd/simulate`)

**Exit**: `go test ./...` green, and a simulated 10-player game runs to
completion with the rules doc's expected numbers (winner ~14-20 coins,
~10-20 min clock).

## M3 - Digital MVP (server + phones)

**Status: MVP built - pending real-phone playtest**

- [x] Go server: rooms, QR join, SSE state stream, reconnects (token in localStorage)
- [x] Mobile web client: join, hand, play card, chef reveal, vote, coin count
- [x] Table screen: QR, orders, timers, feed, start button
- [x] Server-authoritative timers and secrets (hands/roles only sent to their owner)
- [x] Bot seats fill empty chairs, so one human can play a full game
- [ ] Hosted on a small instance
- [ ] 5 players complete a full game on real phones

**Exit**: 5 players complete a full 5-service game on real phones over the
internet.

## M4 - Table screen

**Status: web table screen done - Kaiju client deferred**

- [x] Web table screen: orders, timers, QR, sounds (synthesized, no audio files)
- [x] Kitchen art as a subtle table texture, urgency effects, winner overlay
- [x] Phones-only play: the first joined player can start from their phone
- [ ] Kaiju client (desktop / Android tablet) with kitchen animation - needs the Kaiju engine + Vulkan SDK installed

**Exit**: the table screen is optional - the game is fully playable with
phones only.

## M5 - Print edition

- Print-ready PDFs from `cards_print/`.
- Rules booklet, tally sheets, coin denominations.
- Component list and box text.

**Exit**: a printed prototype plays identically to the digital rules.

## M6 - Balance & public beta

- Telemetry: game length, deliveries vs failures, coin distribution,
  saboteur win rate.
- Tune: coin target, tip value, vote bonus, timer, hand sizes.
- Public hosting + feedback loop.

**Exit**: a stable v2.1 ruleset and a hosted beta with 50+ completed games.

## Guiding constraint

Every milestone must keep the **print edition playable without the app** and
the **app usable without Kaiju**.
