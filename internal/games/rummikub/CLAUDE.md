# internal/games/rummikub: the rules engine

Pure Go, no I/O, no goroutines, no clock. Same `Config` + seed always gives the same game (`New(cfg, seed)` uses its own `rand.Rand`; never the global one). The rules are in [docs/rummikub.md](../../../docs/rummikub.md).

## Invariants

- **A tile is an id, 0-105.** `0..103` are numbered tiles, `104` and `105` are jokers. `Colour`, `Value` and `IsJoker` decode an id; `Colour` and `Value` return -1 and 0 for jokers and invalid ids.
- **Every tile is in exactly one place.** `Game.Validate()` checks that each id occurs once over the racks, table and pool, that racks and opened flags have one entry per seat, and that `Current` is in range. Call it after every change to the state.
- `Game` is the full, unredacted state. It must never be serialized to a client.

## Sets

- `Evaluate(tiles) (Kind, points)` decides whether a list is a group, a run or invalid (invalid is worth 0). Runs are listed low to high; a joker takes the value its position implies. A group or run may not repeat a tile id, and no set has more than two jokers (no such ids exist). It never panics on out-of-range ids.
- `Game.Validate()` requires every table set to be valid.
- `web/src/games/rummikub/set-cases.json` is generated from the table in `set_test.go`, for the web client. Regenerate after changing the table: `go test ./internal/games/rummikub -run TestSetCasesFile -update`. Without `-update` the test fails if the file is stale. The file is in Prettier's layout, so `npm run format:check` must pass.

## Turn flow

- A turn is exactly one of `Play` (the complete new table), `Draw` or `Pass` (only with an empty pool). Each ends the turn, or the game.
- `Play` validates first (`checkTurn`, `checkTable`) and only then calls `applyPlay`, so a refused move changes nothing. The order of the checks decides which error a player sees. `sets` is copied, never kept.
- An emptied rack wins at once and `Current` stays on the winner. When every player passes in a row (`passes`; a play resets it) the game is blocked, `Current` stays on the last player to pass, and `blockedWinner` holds the tie-breaks.
- House rules sit in one place each: free jokers in `checkTiles`, tie-breaks in `blockedWinner`. There is no 3-tile penalty anywhere; `Draw` always takes one tile.
- Error texts are shown to players. `ErrTileUnavailable` must stay the same for a tile in the pool, in another rack, used twice or not existing.

## Adapter (`adapter.go`)

- `Definition` is the games contract. `New` applies the testing overrides (`RummikubRack`, `RummikubMeld`, when above 0) and `First` (sets both `Current` and `First`). `ApplySettings` refuses `stock` and any timer but off/60s/120s; `quick` is 10 tiles.
- `decodeMove` is strict: `sets` on a draw or pass, a missing or null or empty `sets` on play, empty sets, null or out-of-range ids, and more than 106 sets or tiles are `games.ErrBadMove`, checked before any tile is copied.
- Events: `tiles_played` (count = tiles that left the rack), `tile_drawn`, `turn_passed`, each followed by `turn_changed`, or `game_over` with the winner's seat (a blocked game can end on anyone's pass).

## Views

- `Game.ViewFor(seat)` is the only way state reaches a client. It shows the table, pool size, rack counts and `opened` flags; the viewer's own rack is the only rack listed. An out-of-range seat (any, not only -1) is a spectator with `you` -1 and every `rack` null.
- `ViewFor` never writes to the game and shares no memory with it. `result` is null while running and, once there is a winner, `Result` from `stats.go`: `reason`, `stats` by seat, and `awards` by seat from `awards.go`.

## Stats

- `stats.go` counts accepted moves only: `countPlay` runs at the top of `applyPlay` (before the table and rack are replaced), `countDraw` and `countPass` after their checks. `checkTable` never counts.
- Counters live in `tally` per seat (`tallies`, embedded `PlayerStats` shown to clients plus private fields for awards). `tallyFor` writes, `tallyAt` reads; `ViewFor` uses `tallyAt` only.
- `Score` and `TilesLeft` are worked out in `result()`. Scores sum to 0 for both endings; in a blocked game the winner is `Winner`, not the last passer.
- `cloneGame` in `move_test.go` clones `tallies`, so a refused move that touches a counter fails the tests.

## Awards

- `awards.go` holds the catalogue in tie-break order. Each entry scores a seat's claim from `awardFacts` (counters, rack counts and `opened`), and `awards.Assign` (the shared package) picks one distinct award per seat. Ties go to the winner, then the lower rack total, then the lower seat.
- Award facts are counts only, so they may be sent after the game. Racks are read, never listed.
- `TestAwardEarnedAndMissed` needs an earning and a missing case for every award; add one when the catalogue grows.

## Testing

- Tests sit beside the code. Prefer fixed seeds; when you build state by hand, run `Validate()` on it. `buildGame` in `move_test.go` makes a game from racks and a table and puts the rest in the pool; `tableWithout` makes a table that leaves the pool empty.
- Run: `go test ./internal/games/rummikub -count=1` (add `-race` before pushing). Fuzz `Evaluate` with `-fuzz=FuzzEvaluate` when changing it.
- `rummikubtest/` is the bot: `Table` returns the next legal table for the current seat (or nil), `Turn` plays a whole turn (table, else draw, else pass). It is a test helper that uses only exported API, and only tests import it. It reads the game without locking, so call it where the game is owned (in the room, on the room goroutine via `r.exec`).
- `sim_test.go` (package `rummikub_test`, because `rummikubtest` imports this package) plays seeded games with the bot and checks `Validate`, the views and the end-of-game recap after every turn. `export_test.go` exposes `CloneGame` for it. Every bot proposal must be accepted. It asserts that both endings, table rearranging and joker plays occur. `FuzzMoves` mixes raw tables, near-legal variations, bot turns, draws and passes; run it with `-fuzz=FuzzMoves` when changing the engine.
