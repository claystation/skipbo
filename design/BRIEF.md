# Claude Design brief: Skip-Bo Online

Give this file, `docs/protocol.md`, the fixtures in `web/src/protocol/fixtures/` and the rules summary below to Claude Design.

## Direction: fancy

A rich, premium card-table atmosphere. Depth and lighting, felt or glassy surfaces, polished card faces with distinctive art for the wild (Skip-Bo) card, smooth motion. **Dark theme first**; light theme optional.

## Rules summary (so the design shows the right things)

- 2-4 players, 162 cards: numbers 1-12 and Skip-Bo wilds (shown as 0 in the protocol).
- Each player has a **stock pile** (30 cards, top card face up; first to empty it wins), a **hand** of 5, and **4 discard piles** (own side only, only the top card playable).
- **4 shared build piles** in the middle. A pile climbs 1 to 12; a wild takes the next number. A pile reaching 12 is cleared.
- A **draw pile** (shown as a count) feeds hands.
- A turn: play any cards to build piles from hand, stock top or a discard top, then discard one hand card to end the turn.

## Screens

1. Landing: create room (name) or join (name + 5-character code).
2. Lobby: room code and share link, player list (seat, name, connected/away), host-only start button, min/max players.
3. Game table, in 2, 3 and 4-player layouts: build piles and draw pile in the centre, own stock/discard/hand at the bottom, opponents' panels around the sides/top.
4. Game over: winner, standings, rematch action.
5. Reconnecting and error states (connection lost, room not found, room full, game started, server busy).
6. Mobile portrait of the table and lobby (down to ~360px wide).

## Components and states

| Component      | States to show                                                                    |
| -------------- | --------------------------------------------------------------------------------- |
| Card           | 1-12, wild, face-down, stock-top; selected, legal-target, disabled, hover/focus   |
| Build pile     | empty, partial (top number), full/clearing                                        |
| Discard pile   | empty, stacked (top card visible, depth hint), selectable                         |
| Stock pile     | count badge, top card, empty                                                      |
| Hand           | 1-5 cards, own turn vs waiting                                                    |
| Opponent panel | name, stock count + top, hand count, 4 discards, current turn, disconnected, away |
| Turn indicator | your turn, opponent's turn                                                        |
| Toast          | info, error, event (e.g. pile cleared, player disconnected)                       |

## Constraints

- All colours, type, spacing, radii, shadows and motion durations are exported as **CSS custom properties** in `tokens.css` (names in the style `--color-*`, `--font-*`, `--space-*`, `--radius-*`, `--shadow-*`, `--motion-*`).
- Responsive down to ~360px; mobile portrait is a first-class layout.
- Respect `prefers-reduced-motion` (no essential information in motion).
- Accessible contrast (WCAG AA for text and card values).
- **Colour is never the only signal for card values**: the number is always printed, and a pattern/shape/band cue can accompany colour groups.
- Plain CSS, no CSS framework; components are pure and driven by props.

## Inputs

- `docs/protocol.md` and `web/src/protocol/fixtures/*.json`: real server output for `lobby`, `game-2p/3p/4p`, `pile-cleared`, `game-over`, `disconnected`, `error`.
- Card values: 1-12, 0 = wild.

## Output

A single self-contained HTML page exported into `design/export/` (boards of every screen and component, with a Tokens board), with `design/NOTES.md` describing token names, component anatomy and any open questions. UI issues reference this folder.

## Done when

The brief is written (this file) and a first design round is imported into `design/export/`. See `design/NOTES.md` for the current status.
