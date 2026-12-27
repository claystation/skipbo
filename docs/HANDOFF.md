# Handoff

Updated 2026-12-27. Max 40 lines; replace old content, do not append.

## Done
- Phases 1 to 4: platform server (#169), platform frontend (#170), Rummikub engine (#171), Rummikub table (#174).
- Phase 5, launch, in one pull request: whole Rummikub games in the end-to-end tests (#165), docs for two games (#166), Rummikub on the home page (#167).

## Next (owner)
- Play one game of each on a real phone, with at least two people.
- Merge the launch pull request, then the release pull request (#173, a major version). Running games end when the server restarts.
- The multi-game plan (#123) is then complete. Nothing else is planned.

## Key decisions
- An issue holds the task and its acceptance criteria. How to delegate is in `CLAUDE.md`, which wins over the epic where they differ.
- A Rummikub turn is composed in the browser and sent as one complete new table. The server accepts or refuses it as a whole.
- With only rack tiles picked up, a tap on any table tile puts them in that set. To combine table and rack tiles, pick up the table tile first, or drag.
- House rules: jokers on the table move freely, out of time means draw one tile, a Quick game has 10 tiles, one game is one round.
- Each game brings its own event sounds (`soundsFor` in the module).
- The repository, image, `SKIPBO_*` variables, metrics and storage keys keep their old names.
- End-to-end Rummikub games deal 24 tiles and accept any opening, which keeps the pool small and the games short.

## Known problems
- The end-to-end suite takes more than twice as long as before Rummikub (#165 asked for less): a full Rummikub game is about 100 turns.
- On a phone a rack of about 20 tiles or more scrolls sideways, and so does the statistics table after a game (both games).
- A set of one tile shows its warning on three or four lines on a phone.
