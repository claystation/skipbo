# Handoff

Updated 2026-12-25. Max 40 lines; replace old content, do not append.

## Done
- Phase 1, platform server (#169): rooms run any game through one contract.
- Phase 2, platform frontend (#170): the Clays Spellen Planeet home page and one UI module per game.
- Phase 3, Rummikub engine (#171): rules, scoring, awards, player views and a test bot, all on the server.
- The Rummikub look is agreed (#168): `design/RUMMIKUB.md`.

## Next
- Phase 4, the Rummikub table in the browser: issues #152 to #164. Start with #152 (theme) and #153 (tiles and sets).
- Then phase 5, launch: #165 to #167.
- The order and what blocks what are in the epic, #123. Wait for the owner before you start a phase.

## Key decisions
- An issue holds the task and its acceptance criteria. How to delegate is in `CLAUDE.md`, which wins over the epic where they differ.
- A Rummikub turn is composed in the browser and sent as one complete new table. The server accepts or refuses it as a whole.
- House rules: jokers on the table move freely, out of time means draw one tile, a Quick game has 10 tiles, one game is one round.
- The repository, image, `SKIPBO_*` variables, metrics and storage keys keep their old names.

## Known problems
- Rummikub works on the server but has no UI yet, so the home page does not list it.
- The end-to-end tests play only Skip-Bo; Rummikub follows in #165.
- Do not merge the release pull request (#173) before the launch (#167).
- The protocol is now version 2. A page that was open before the update needs a manual refresh.
