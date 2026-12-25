# internal/games/skipbo: the rules engine

Pure Go, no I/O, no goroutines, no clock. Same `Config` + seed always gives the same game (`New(cfg, seed)` owns its own `rand.Rand`; never use the global one).

## Invariants

- **Top of every pile is the last slice element** (stock, hand, discard, build, draw).
- **Build piles are always `1..len`.** The next needed number is `len+1` (`nextNeeded`); a pile reaching `MaxValue` (12) moves to `Recycle`.
- **Wilds are stored as `Wild` (0), never as the number they stand for.** The card-conservation check relies on this (18 wilds, 12 of each number, 162 total).
- **`Game.Validate()` must hold after every move.** If you add a pile or a card location, add it to `allPiles()` in `invariant.go` or conservation checks silently miss it.
- `Game` is the full, unredacted state. It must never be serialized to a client; use `ViewFor(seat)`.

## Turn flow (see `move.go`)

- `Play`: from hand, stock top or a discard top onto a build pile. Emptying the hand mid-turn refills it immediately.
- `Discard`: ends the turn; the next player draws back to `HandSize` (`endTurn` / `drawTo`). When the draw pile is empty, `Recycle` is reshuffled into it.
- `Pass`: only for a player with no hand cards when draw and recycle are both exhausted. If every player passes in a row, `breakStalemate` recycles the unfinished build piles.
- The game ends the instant a stock pile is empty (`Winner` set).
- Rule violations return the sentinel errors at the top of `move.go` (`ErrNotYourTurn`, `ErrIllegalPlay`, ...). `internal/room` maps them to protocol error codes, so add or rename one in both places.

## View

`View` / `PlayerView` JSON tags are part of the wire protocol. Changing them is a protocol change (see the root `CLAUDE.md`: four places, fixtures included). `ViewFor` shares no memory with the game and emits `[]` rather than `null` for empty discard piles and the viewer's own empty hand; keep that.

## Testing

- Tests sit beside the code. `sim_test.go` plays 1500 random bot games per player count (150 with `-short`), calling `Validate()` after every turn, and has `FuzzMoves` (arbitrary, often illegal moves must never panic or break conservation).
- Run one test: `go test ./internal/games/skipbo -run TestName -count=1`. Fuzz: `go test ./internal/games/skipbo -run '^$' -fuzz FuzzMoves -fuzztime 30s`.
- The package takes about 15 seconds under `-race`; use `-short` while iterating.
- Prefer table tests with a fixed seed over hand-built state. When you must build state by hand, run `Validate()` on it.
