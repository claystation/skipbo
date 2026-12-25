# internal/games/rummikub: the rules engine

Pure Go, no I/O, no goroutines, no clock. Same `Config` + seed always gives the same game (`New(cfg, seed)` uses its own `rand.Rand`; never the global one). The rules are in [docs/rummikub.md](../../../docs/rummikub.md).

## Invariants

- **A tile is an id, 0-105.** `0..103` are numbered tiles, `104` and `105` are jokers. `Colour`, `Value` and `IsJoker` decode an id; `Colour` and `Value` return -1 and 0 for jokers and invalid ids.
- **Every tile is in exactly one place.** `Game.Validate()` checks that each id occurs once over the racks, table and pool, that racks and opened flags have one entry per seat, and that `Current` is in range. Call it after every change to the state.
- `Game` is the full, unredacted state. It must never be serialized to a client.

## Testing

- Tests sit beside the code. Prefer fixed seeds; when you build state by hand, run `Validate()` on it.
- Run: `go test ./internal/games/rummikub -count=1` (add `-race` before pushing).
