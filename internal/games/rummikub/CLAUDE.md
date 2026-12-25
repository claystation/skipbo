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

## Views

- `Game.ViewFor(seat)` is the only way state reaches a client. It shows the table, pool size, rack counts and `opened` flags; the viewer's own rack is the only rack listed. An out-of-range seat (any, not only -1) is a spectator with `you` -1 and every `rack` null.
- `ViewFor` never writes to the game and shares no memory with it. `result` is null while running and `{}` once there is a winner; `Result` is empty until the stats are added.

## Testing

- Tests sit beside the code. Prefer fixed seeds; when you build state by hand, run `Validate()` on it. `buildGame` in `move_test.go` makes a game from racks and a table and puts the rest in the pool; `tableWithout` makes a table that leaves the pool empty.
- Run: `go test ./internal/games/rummikub -count=1` (add `-race` before pushing). Fuzz `Evaluate` with `-fuzz=FuzzEvaluate` when changing it.
