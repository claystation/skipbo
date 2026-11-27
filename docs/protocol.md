# Wire protocol (version 1)

The contract between the Go server, the React frontend and the Claude Design fixtures. The Go source of truth is [`internal/protocol`](../internal/protocol/protocol.go); the TypeScript mirror is [`web/src/protocol/types.ts`](../web/src/protocol/types.ts). Real server output for every screen state lives in [`web/src/protocol/fixtures`](../web/src/protocol/fixtures) and is verified by `go test ./internal/protocol` (regenerate with `-update`).

Bump `Version` on any breaking change. Additive changes (new optional fields, new event kinds) are not breaking, so clients must ignore unknown fields and event kinds.

## Transport

One WebSocket per player at `/ws`. Every frame is a single JSON text message with a `type` field. The server sends `hello` first. A client must not send anything but the messages below; the server answers anything else with `error`.

## Client → server

| `type`        | Fields                       | Meaning                                                                                                                                                                                                                                                                                                                                                             |
| ------------- | ---------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `create_room` | `name`                       | Create a room and sit down as host (seat 0).                                                                                                                                                                                                                                                                                                                        |
| `join_room`   | `name`, `code`               | Join a lobby by its 5-character code (case-insensitive).                                                                                                                                                                                                                                                                                                            |
| `rejoin`      | `code`, `token`              | Resume a seat after a refresh or dropped connection.                                                                                                                                                                                                                                                                                                                |
| `start_game`  |                              | Host only: start with 2–4 players.                                                                                                                                                                                                                                                                                                                                  |
| `play`        | `from: {kind, index?}`, `to` | Play a card onto build pile `to` (0–3).                                                                                                                                                                                                                                                                                                                             |
| `discard`     | `handIndex`, `pile`          | Discard a hand card on own discard pile; ends the turn.                                                                                                                                                                                                                                                                                                             |
| `pass`        |                              | End the turn with an empty hand (only possible when the draw pile is exhausted).                                                                                                                                                                                                                                                                                    |
| `rematch`     |                              | After a game ends: mark yourself ready for another game. When every connected player is ready (at least 2), the next game starts at once. Repeating it is harmless.                                                                                                                                                                                                 |
| `react`       | `reaction`                   | During a running game: show a quick reaction to everyone. `reaction` is one of `clap`, `wow`, `upside_down`, `nice_one`, `hurry_up` (clients choose the emoji or label). Rate limited per seat (burst of 3, then 1 per second, else `rate_limited`); refused with `not_in_game` outside a running game and `illegal_move` for an away seat. Never stored or logged. |
| `leave`       |                              | Leave the room. In a lobby the seat is freed; in a game the player forfeits the seat to the server (see `player_left`).                                                                                                                                                                                                                                             |

`from.kind` is `hand` (`index` = hand position), `stock` (top card, no `index`) or `discard` (`index` = discard pile, top card). Indexes are zero-based. Clients never send card values: the server looks the card up itself.

Messages are validated strictly: unknown fields, unknown types, missing fields and negative or absurdly large indexes (1024 and up) are rejected with `bad_request`. An index that is well-formed but names no such pile or card (for example build pile 7) reaches the engine and is rejected with `illegal_move`.

## Server → client

| `type`       | Fields                                              | When                                                                                                                                  |
| ------------ | --------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| `hello`      | `version`                                           | Right after connecting.                                                                                                               |
| `joined`     | `code`, `token`, `seat`                             | After `create_room`, `join_room` and `rejoin`. **Store the token** (e.g. in `localStorage`); it is the only way to get the seat back. |
| `room_state` | `room`                                              | Whenever the roster or any player's connection state changes. Sent per recipient.                                                     |
| `game_state` | `view`                                              | After every state change in a running game, per recipient.                                                                            |
| `event`      | `kind`, optional `seat`, `pile`, `card`, `reaction` | Hints for animations and toasts; see below.                                                                                           |
| `error`      | `code`, `msg`                                       | A message was rejected. Sent to the sender only; never changes state.                                                                 |

### `room_state.room`

`code`, `phase` (`lobby` / `playing` / `finished`), `you` (the recipient's seat), `host` (seat), `minPlayers`, `maxPlayers`, and `players[]` of `{seat, name, connected, away, ready}`. `ready` is `true` once the player has asked for a rematch after a game ended (always `false` otherwise). `connected: false` with `away: false` is a player inside the reconnect grace period; `away: true` means the grace period expired and the server plays that seat's turns until they return.

### `game_state.view`

The recipient's redacted snapshot; this is the anti-cheat boundary. Defined by `game.View`:

- `you`: the recipient's seat. `current`: whose turn it is. `winner`: seat or `null`.
- `build[]`: height of each of the 4 build piles, which is also the number on top (0 = empty). A wild counts as the number it stands for.
- `drawCount`: cards left to draw, including completed piles waiting to be reshuffled.
- `players[]` indexed by seat: `stockCount`, `stockTop` (`null` when empty), `handCount`, `hand` (own cards, otherwise `null`) and `discard` (4 piles, bottom to top, public).
- `result`: `null` while the game is running; once there is a winner, the same value for every recipient (see below).
- Cards are numbers: 1–12, and `0` is a Skip-Bo wild.

#### `result` (stats and awards)

Only present once `winner` is set, and always sent as part of the final `view` (also after a rejoin). It carries counts and, for one award, a single stock card value; it never carries hands or draw-pile order:

- `stats[]` indexed by seat: `cardsPlayed` (plays onto build piles), `stockPlayed`, `discarded`, `wildsPlayed`, `pilesCompleted` (build piles that player took to 12) and `mostInTurn` (most plays in one turn).
- `awards[]` indexed by seat: `{id, value, card?}`. Every seat gets a different `id`; the server picks the assignment, so all clients show the same thing. `value` is the number behind the title (for `stuck`, the number of turns, and `card` the stock card that stayed on top). Clients own the wording and must show a neutral title for an `id` they do not know.
- Award ids: `wild_child`, `combo_king`, `pile_closer`, `fresh_hands`, `architect`, `stock_sprinter`, `clean_desk`, `so_close`, `hoarder`, `leaning_tower`, `cold_hands`, `dragons_hoard`, `discard_dumper`, `stuck`, `wild_on_a_one`, `bottom_of_pile`, `stock_slacker`, `nothing_to_see` and the fallbacks `steady_hand`, `good_sport`, `cool_customer`, `table_regular`. New ids can be added without a version bump.
- `dragons_hoard` (wilds still held in hand) and `cold_hands` (turns on which no card in hand, stock or discard could be played) are derived from hidden hands. They are computed only after the game has ended and expose just those counts. `stuck` sends `card`, the stock card that stayed on top; `0` is a Skip-Bo.

A player's hand is refilled at the start of their own turn, so `handCount` of the player who just discarded is below 5 until their next turn.

Snapshots are complete, not diffs. Clients animate by diffing consecutive snapshots and may use events as hints.

### Events

Events describing a transition are sent immediately **before** the `game_state` that results from it, in the order they happened.

| `kind`                | Fields                 | Meaning                                                                                                                                                                     |
| --------------------- | ---------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `card_played`         | `seat`, `pile`, `card` | `card` (0 = wild) went onto build pile `pile`.                                                                                                                              |
| `pile_cleared`        | `pile`                 | Build pile `pile` reached 12 and was recycled.                                                                                                                              |
| `card_discarded`      | `seat`, `pile`, `card` | `card` went onto the seat's discard pile `pile`; the turn ended.                                                                                                            |
| `turn_changed`        | `seat`                 | It is now `seat`'s turn.                                                                                                                                                    |
| `game_over`           | `seat`                 | `seat` emptied their stock pile and won.                                                                                                                                    |
| `player_disconnected` | `seat`                 | Connection lost; the grace period started.                                                                                                                                  |
| `player_reconnected`  | `seat`                 | The seat is connected again.                                                                                                                                                |
| `player_away`         | `seat`                 | The grace period expired; the server now plays this seat's turns.                                                                                                           |
| `player_left`         | `seat`                 | The player left the game for good.                                                                                                                                          |
| `reaction`            | `seat`, `reaction`     | `seat` sent a quick reaction (see `react`). Sent to everyone including the sender, on its own: no `game_state` follows, so clients must not treat it as part of a snapshot. |

### Error codes

| `code`               | Meaning                                                  |
| -------------------- | -------------------------------------------------------- |
| `bad_request`        | Malformed, unknown or invalid message.                   |
| `rate_limited`       | Too many messages; slow down.                            |
| `invalid_name`       | Nickname empty, too long or taken in this room.          |
| `room_not_found`     | No room with that code.                                  |
| `room_full`          | The room already has 4 players.                          |
| `game_started`       | The room is no longer in the lobby.                      |
| `not_in_room`        | The message needs a room and the connection has none.    |
| `already_in_room`    | The connection already has a seat.                       |
| `not_host`           | Only the host can do that.                               |
| `not_enough_players` | Fewer than 2 players.                                    |
| `not_in_game`        | No game is running.                                      |
| `not_your_turn`      | Out-of-turn move.                                        |
| `illegal_move`       | The engine rejected the move (`msg` says why).           |
| `bad_token`          | `rejoin` with an unknown token, or the room is gone.     |
| `too_many_rooms`     | The server is at its room limit.                         |
| `server_busy`        | The server is shutting down or could not start the game. |

## Lifecycle

1. Connect to `/ws`; receive `hello`.
2. `create_room` / `join_room` → `joined` + `room_state`. Everyone in the room gets a fresh `room_state` on every roster change.
3. Host sends `start_game` → every player gets `room_state` (phase `playing`) and `game_state`.
4. Players send `play` / `discard` / `pass`; each accepted move produces events followed by a `game_state` for everyone.
5. When a game ends (`game_over`, phase `finished`) each player may send `rematch` to opt in; every opt-in produces a `room_state` (phase still `finished`) whose `players[].ready` shows who has. Once every player who still holds a seat is ready, and there are at least 2, the room deals a new game straight away: `room_state` with phase `playing`, then `game_state`, with no lobby step. The host may instead send `start_game` while phase is `finished` to start with the players who are ready now (`not_enough_players` if fewer than 2). A player whose connection dropped keeps their seat for the grace period and is waited for; once it expires (`away: true`) the room stops waiting. Seats that left or are away, and players who had not opted in when the host started, lose their seat: connected ones receive an `error` with code `bad_token`, and their token stops working. Remaining players keep their order, so seats can renumber. Reconnect tokens of the remaining players keep working across games.
   The first turn rotates: the player who took the first turn of the previous game is skipped and the next remaining seat clockwise goes first. (The very first game of a room starts with a random seat.)
6. On refresh or reconnect, open a new socket and send `rejoin` with the stored `code` and `token`. The server answers `joined`, `room_state` and, in a game, `game_state`.

## Disconnects and cleanup

- A dropped connection keeps its seat for a grace period (server flag `-grace`, default 1 minute). Others see `connected: false` in `room_state` and, in a game, a `player_disconnected` event.
- `rejoin` with the stored token restores the seat at any time while the room exists; a connection still attached to that seat is closed. In a lobby the seat is freed once the grace period ends, so the token stops working.
- In a game, when the grace period ends the seat is `away` (`player_away`): the server plays its turns (it discards the first hand card on the first discard pile, or passes with an empty hand) until the player rejoins. `leave` during a game forfeits the seat the same way, at once (`player_left`), and the token stops working.
- A room with nobody connected is deleted after the idle timeout (`-idle`, default 10 minutes), and a finished room as soon as the last player disconnects. Rejoining a deleted room answers `bad_token`, the same as an unknown token.

## Limits

The server defends itself against misbehaving clients; the defaults are configurable (see the README):

- Messages are limited to 2 KiB; a larger one closes the connection (close code 1009). Strings are capped at 256 bytes and indexes at 1023 before the engine sees them.
- Each connection may send a burst of 30 messages and 10 per second sustained. Beyond that messages are dropped with `rate_limited`; a connection that keeps flooding is closed (1008).
- Only text frames are accepted; binary frames close the connection (1003).
- The server accepts at most 2000 open WebSockets (HTTP 503 otherwise) and 1000 open rooms (`too_many_rooms`).
- The `Origin` header of browser connections must match the page's host or an allowed origin (HTTP 403 otherwise).
- Nicknames lose control and invisible formatting characters, collapse whitespace, must be 1–20 characters and are unique within a room, ignoring case.

## Fixtures

| File                                           | Content                                                                                    |
| ---------------------------------------------- | ------------------------------------------------------------------------------------------ |
| `hello.json`                                   | `hello`                                                                                    |
| `joined.json`                                  | `joined`                                                                                   |
| `lobby.json`                                   | `room_state`, lobby with 3 players, recipient is seat 1                                    |
| `disconnected.json`                            | `room_state` mid-game: one player in the grace period, one away                            |
| `game-2p.json`, `game-3p.json`, `game-4p.json` | `game_state` mid-game, recipient is seat 0                                                 |
| `pile-cleared.json`                            | `game_state` right after a build pile reached 12                                           |
| `game-over.json`                               | `game_state` with a winner, recipient is the loser (seat 1)                                |
| `game-over-4p.json`                            | `game_state` of a played-out 4-player game with real stats and awards, recipient is seat 0 |
| `events.json`                                  | array with one `event` of every kind                                                       |
| `error.json`                                   | `error`                                                                                    |
