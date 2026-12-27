# internal/room: rooms, seats and the game

Owns rooms, seats, reconnect tokens and the running game. The HTTP/WebSocket layer in front of it is covered in `../server/CLAUDE.md`.

## The actor model

- **One goroutine per `Room`** (`Room.run`) executes functions from the `cmds` channel. All room state (`members`, `phase`, `game`, timers) is read and written only there. The code below the `---- everything below runs on the room goroutine ----` marker in `room.go` assumes that.
- Get onto the goroutine with `exec(fn)` (waits; returns false if the room stopped) or `post(fn)` (no wait; used by timers). `stop()` is safe from any goroutine. `Manager.mu` guards only the room registry.
- `Session` is one connection's handle. Its methods are called from that connection's single read-loop goroutine; they hand work to the room via `exec`.
- `Sender.Send` **must never block** (the server drops slow clients) and `Close` must not wait for the peer. Test fakes keep that promise too.
- Events are emitted **before** the `game_state` that results from them, in order. `game_state` and `room_state` are built **per recipient** (`ViewFor(seat)`); never broadcast one shared view.
- Every refusal is a `*protocol.Error` from `reject(code, msg)`; errors from the game are translated in `moveError` (`play.go`). Don't invent codes here; they live in `internal/protocol` and `docs/protocol.md`.
- The room knows its game only through `games.Definition` and `games.Game` ([docs/PLATFORM.md](../../docs/PLATFORM.md)), looked up in `internal/games/catalog`; it passes a move on unread. Every accepted move, a player's or the server's, goes through `applied`, because any move can end the game and any seat can win it.
- Presence: a dropped connection keeps its seat for `GraceTimeout`; after that the seat is `away` and `autoplay` plays for it (`Game.AutoMove`, which may end the game). `leave` mid-game forfeits at once and the token stops working. A rejoin replaces the old connection, and stale `out` values are ignored (see the `m.out != out` checks). Keep that when touching lifecycle code.
- Turn timer (`timer.go`): with `settings.timer` on (the game's `TurnTime` gives the length), the room goroutine runs a per-turn clock that `publish` restarts after every move. On expiry the server plays the turn like for an away seat; two timeouts in a row mark a connected seat `away` until a move, reaction, rematch request or `resume` (`touch`). Tests shorten it with `Config.TurnTimeout`.
- Rooms with nobody present are deleted after `IdleTimeout` (see `occupied`: connected, and during a game not away); a finished room immediately.
- Tests: `fakeConn` records messages; use short `GraceTimeout` / `IdleTimeout`, and `Config.Seed` / `Config.Testing` for deterministic short games. Always run with `-race`.
