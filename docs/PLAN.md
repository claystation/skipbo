# Skip-Bo Online: Project Plan

> The project is now Clays Spellen Planeet, a platform with two games (Skip-Bo and Rummikub). See [`PLATFORM.md`](PLATFORM.md) for how it is built.

> **Status:** this is the original plan. Milestones M0–M5 are shipped (v1.0.0). Where it differs from the code, [`protocol.md`](protocol.md) and the code win; the sections below are kept as design history and roadmap.

Goal: a browser-based multiplayer Skip-Bo for 2–4 players with live updates and a polished UI.

## 1. Rules we implement

Sources: Mattel's official sheet (<https://service.mattel.com/instruction_sheets/42050-Skip-Bo.pdf>), [Wikipedia](https://en.wikipedia.org/wiki/Skip-Bo), [Board Game Capital](https://www.boardgamecapital.com/skip-bo-rules.htm).

- **Deck:** 162 cards: 12 × each number 1–12, plus 18 Skip-Bo wilds.
- **Stock pile (goal pile):** 30 cards each for 2–4 players, face down with the top card face up. First to empty it wins.
- **Hand:** 5 cards. Draw back up to 5 at the start of every turn. If you play all 5 during a turn, draw 5 more immediately and keep going.
- **Build piles:** 4 shared piles in the middle. A pile starts with a 1 (or a wild acting as 1) and goes up by one to 12. A wild takes the next number in sequence. A pile that reaches 12 is cleared and recycled into the draw pile.
- **Discard piles:** 4 per player, own side only. Cards can be stacked in any order, but only the top card can be played.
- **Turn:** Play any number of cards onto build piles from your hand, the top of your stock pile, or the top of any of your discard piles. The turn ends when you discard one hand card onto a discard pile.
- **Draw pile empty:** Shuffle the completed build piles to make a new draw pile.

Decisions I'm making unless you object:
- Random starting player (the official rule is a stock-pile card comparison, which is pointless online).
- The game ends the instant a stock pile is empty.
- No partnership or 5–6 player mode in v1. The engine will take config parameters, so these stay possible later.

## 2. Architecture

```
┌──────────────┐  WebSocket (JSON)   ┌─────────────────────────────┐
│ Web client   │◄───────────────────►│ Go server (single binary)   │
│ (SPA)        │   intents ──►       │  ├ internal/game  (pure)    │
│              │   ◄── state views   │  ├ internal/room  (hub)     │
└──────────────┘                     │  ├ internal/server (http/ws)│
                                     │  └ embedded frontend (embed)│
                                     └─────────────────────────────┘
```

- **Server-authoritative engine.** `internal/game` is pure Go (no I/O), fully unit-tested, seedable RNG. Clients send *intents* and the server validates them.
- **Per-player views.** The server sends each player a redacted snapshot: own hand visible, opponents' hands hidden (counts only), draw pile as a count. This is the anti-cheat boundary.
- **Snapshots, not diffs.** Every state change broadcasts a full view. State is tiny, so this is simple and robust, and the client can animate by diffing.
- **Rooms.** A 5-character room code. The host creates a room, others join by code or link, and the host starts the game.
- **Reconnect.** A player token in localStorage lets a refresh or dropped connection resume the seat. The room shows a "disconnected" state and has a grace period.
- **One artifact.** The frontend is built and embedded into the Go binary with `//go:embed`. One Docker image, no separate web server.

Proposed stack (open to your input, see questions):
- Go 1.24+, stdlib `net/http`, `coder/websocket`, `log/slog`.
- Frontend: React + TypeScript + Vite, plain CSS with variables (design tokens). Motion library for card animations.
- Docker multi-stage build to a distroless image, published to GHCR.
- CI: GitHub Actions (go vet/test/golangci-lint, frontend lint/typecheck/test, docker build).
- release-please with Conventional Commits. A release publishes a tagged image.

## 3. Protocol

The wire protocol is specified in [`protocol.md`](protocol.md) (messages, events, error codes, lifecycle, limits). It is the **contract between backend and the Claude Design / UI work**: a versioned spec plus TypeScript types and JSON fixtures generated from real server output.

## 4. Working with Claude Design

To keep design and implementation decoupled:
1. **Design inputs I'll give you:** the game-state JSON fixtures, a screen list, and a component inventory, so the designs are grounded in real data.
2. **Screens to design:** landing (create / join), lobby, game table (2/3/4-player layouts), game over, reconnecting / error states, mobile portrait layout.
3. **Components:** card (1–12, wild, face-down, stock-top), build pile, discard pile, stock pile, hand, opponent panel, turn indicator, toast.
4. **Tokens first:** colors, type, spacing, radii and shadows as CSS custom properties in one `tokens.css`. Claude Design output maps onto that file.
5. **Dev gallery** (`/dev/gallery`): every component and table state rendered from fixtures with no backend, so designs can be checked and iterated in isolation.
6. **Handoff folder:** `design/` holds exported HTML/CSS/assets and notes. UI issues reference it.

## 5. Milestones and issues

**M0 Foundation**
1. Repo scaffolding: Go module, folder layout, Makefile, README, `.gitignore`, `.editorconfig`.
2. CI: Go test/lint, frontend check, Docker build.
3. release-please config, Conventional Commits, PR title check.
4. Dockerfile (multi-stage, embed frontend) + `docker-compose.yml` for local dev.
5. Frontend scaffold: Vite + React + TS, lint/format/test setup, dev proxy to the Go server.

**M1 Game engine (pure Go)**
6. Cards, deck, shuffle (seedable), setup for 2–4 players.
7. Game state and move validation: play to build, discard, draw, hand refill, pile clearing and recycling.
8. Win condition, turn flow, edge cases (empty draw pile, wild handling, last stock card).
9. Per-player view redaction + JSON serialisation.
10. Property/fuzz tests: card conservation (always 162), random-play simulation to completion.

**M2 Server and realtime**
11. Protocol spec (`docs/protocol.md`) + TS types + fixtures. **This one unblocks the UI.**
12. HTTP server, WebSocket endpoint, connection lifecycle, heartbeat.
13. Rooms: create/join by code, lobby, host start, 2–4 player limits.
14. Intent handling → engine → per-player broadcast.
15. Reconnect/rejoin, disconnect grace period, room cleanup.
16. Rate limits, message size limits, origin check, input validation.

**M3 Design (parallel with M1–M2)**
17. Claude Design brief: screens, components, states, fixtures.
18. Design tokens + base components from the approved designs.
19. Dev gallery with fixtures.

**M4 Frontend**
20. WebSocket client, state store, reconnect logic.
21. Landing, create/join, lobby.
22. Game table: layout for 2/3/4 players, hand, piles, turn indicator.
23. Interaction: select card → highlight legal targets → play (click and drag).
24. Animations: draw, play, pile clear, turn change.
25. Game over screen + rematch.
26. Responsive/mobile + accessibility (keyboard, contrast, reduced motion).

**M5 Polish and release**
27. Sound (optional, mutable) and settings.
28. Observability: structured logs, `/healthz`, basic metrics.
29. E2E tests (Playwright, 2–4 browser contexts playing a full game).
30. First release via release-please; deployment docs.

**Later / ideas:** bots to fill seats, spectators, partnership mode, 5–6 players, in-game chat/emotes, accounts and stats, i18n.

## 6. Labels

`area:engine`, `area:server`, `area:frontend`, `area:design`, `area:infra`, `type:feature`, `type:chore`, `blocked`, `good first slice`.
