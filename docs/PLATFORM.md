# Platform: how a game plugs in

The site is **Clays Spellen Planeet**. It hosts several games; each keeps its own name and look.

| Game id    | Name on screen         | Look                        |
| ---------- | ---------------------- | --------------------------- |
| `skipbo`   | Clays SkipBo Paradijs  | dark, classy, brass on felt |
| `rummikub` | Clays Cijfer Polonaise | see `design/RUMMIKUB.md`    |

## Layers

```
web/src/games/<id>/  <-- WebSocket -->  internal/server --> internal/room --> internal/games (contract)
                                                                  |                ^
                                                                  v                | implements
                                                     internal/games/catalog --> internal/games/<id>
```

- `internal/room` owns rooms, seats, reconnects, timers, reactions and rematches. It never imports one particular game.
- `internal/games` is the contract. `internal/games/<id>` holds a pure rules engine plus `adapter.go`, which implements the contract.
- `internal/games/catalog` lists the games that exist. Adding a game means one line there.
- `internal/games/awards` is shared by the engines to give every seat a different award.
- Import direction: `catalog -> <id> -> games -> protocol` (`<id>` also imports `games/awards`). `internal/protocol` imports no game.

## The contract (`internal/games/games.go`)

```go
// Definition is a kind of game. It is stateless.
type Definition interface {
	ID() string
	Players() (min, max int)
	DefaultSettings() protocol.Settings
	// ApplySettings merges patch into cur: an omitted (empty) field keeps its value.
	// A field or value this game does not have is an error.
	ApplySettings(cur, patch protocol.Settings) (protocol.Settings, error)
	// TurnTime is the length of a turn under these settings; 0 means no timer.
	TurnTime(s protocol.Settings) time.Duration
	New(o Options) (Game, error)
}

type Options struct {
	Players  int
	Seed     int64
	First    int // seat that moves first; negative leaves it to the seed
	Settings protocol.Settings
	Testing  Testing
}

// Testing holds the overrides behind the testing-only server flags. Zero means "not set".
type Testing struct {
	SkipboStock  int
	RummikubRack int
	RummikubMeld int
}

// Game is one running game. The room goroutine is its only caller.
type Game interface {
	Current() int
	Winner() (seat int, over bool)
	// Move decodes, validates and applies one move. On error nothing has changed.
	// The events are in order and include turn_changed or game_over.
	Move(seat int, raw json.RawMessage) ([]protocol.Event, error)
	// AutoMove plays a whole turn for a player who is away or out of time.
	AutoMove(seat int) ([]protocol.Event, error)
	// ViewFor is the redacted snapshot for one seat. It must marshal to JSON with
	// the fields game, you, current, winner, players and result.
	ViewFor(seat int) any
}

var (
	ErrNotYourTurn = errors.New("not your turn")     // -> not_your_turn
	ErrGameOver    = errors.New("game is over")      // -> not_in_game
	ErrBadMove     = errors.New("malformed move")    // -> bad_request
)
// Any other error from Move becomes illegal_move, with its text as msg.
```

A game can end on **any** move, including `AutoMove`, and the winner need not be the player who moved.

## Wire format

- `create_room` carries `game` (omitted means `skipbo`). `room_state.room.game` and `game_state.view.game` say which game it is.
- Every move is `{"type":"move","move":{"kind":"...", ...}}`. The room passes `move` on unread; the game decodes it strictly.
- Lobby, seats, reconnects, reactions, rematch and error codes are the same for every game. Settings values (`room.settings`) differ per game.
- Event kinds share one flat list in `internal/protocol/protocol.go`.

## Frontend

- `web/src/games/<id>/` holds everything specific to a game. `web/src/games/registry.ts` lists the modules; `GameModule` in `web/src/games/types.ts` says what each provides.
- The home page shows a card for every module with `listed: true`; each game also has its own page at `/<id>`.
- Shared screens (home, landing form, lobby, game over) read text and components from the module and contain no `if (game === ...)`.
- `AppRoot` sets `data-game`; a game's theme overrides tokens under `.sb-app[data-game='<id>']`.

## Kept on purpose

The repository, Go module path, binary, Docker image, `SKIPBO_*` variables, `skipbo_*` metric names and the `skipbo.session` / `skipbo.settings` storage keys keep their names. Renaming them would break existing deployments and saved settings for no gain to players.

## Adding another game

1. Engine and `adapter.go` in `internal/games/<id>`, one line in `catalog`.
2. Protocol vocabulary: `protocol.go` (the game id, settings values, event kinds), `docs/protocol.md`, `types.ts` (including `GameId`), fixtures.
3. Module in `web/src/games/<id>`, one line in `registry.ts`, its CSS (a theme file) imported in `web/src/main.tsx`.
4. An e2e game played to the end. If it needs short games, add a field to `games.Testing` and a testing flag in `cmd/skipbo/main.go`.
