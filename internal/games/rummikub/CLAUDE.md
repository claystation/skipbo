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

## Testing

- Tests sit beside the code. Prefer fixed seeds; when you build state by hand, run `Validate()` on it.
- Run: `go test ./internal/games/rummikub -count=1` (add `-race` before pushing). Fuzz `Evaluate` with `-fuzz=FuzzEvaluate` when changing it.
