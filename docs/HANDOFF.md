# Handoff

Updated 2026-12-25. Max 40 lines; replace old content, do not append.

## Done
- Phase 1, platform server (#169), phase 2, platform frontend (#170), phase 3, Rummikub engine (#171).
- Phase 4, the Rummikub table (#152 to #164): Clays Cijfer Polonaise can be played from start to finish at `/rummikub`, on phone and desktop, with lobby rules, sounds, motion, statistics, awards and rematch.

## Next
- Phase 5, launch: #165 (Rummikub in the end-to-end tests), #166 (docs), #167 (launch, by the owner).
- Wait for the owner before you start it.

## Key decisions
- An issue holds the task and its acceptance criteria. How to delegate is in `CLAUDE.md`, which wins over the epic where they differ.
- A Rummikub turn is composed in the browser and sent as one complete new table. The server accepts or refuses it as a whole.
- With only rack tiles picked up, a tap on any table tile puts them in that set. To combine table and rack tiles, pick up the table tile first, or drag.
- House rules: jokers on the table move freely, out of time means draw one tile, a Quick game has 10 tiles, one game is one round.
- Each game brings its own event sounds (`soundsFor` in the module).
- The repository, image, `SKIPBO_*` variables, metrics and storage keys keep their old names.

## Known problems
- Rummikub is hidden from the home page (`listed: false` in `web/src/games/rummikub/index.tsx`) until the launch.
- The end-to-end tests play only Skip-Bo (#165).
- On a phone a rack of about 20 tiles or more scrolls sideways, and so does the statistics table after a game (both games).
- A set of one tile shows its warning on three or four lines on a phone.
- Do not merge the release pull request (#173) before the launch (#167).
