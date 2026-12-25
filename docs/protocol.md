# Wire protocol (version 2)

The contract between the Go server, the React frontend and the Claude Design fixtures. The Go source of truth is [`internal/protocol`](../internal/protocol/protocol.go); the TypeScript mirror is [`web/src/protocol/types.ts`](../web/src/protocol/types.ts). Real server output for every screen state lives in [`web/src/protocol/fixtures`](../web/src/protocol/fixtures) and is verified by `go test ./internal/protocol` (regenerate with `-update`).

Bump `Version` on any breaking change. Additive changes (new optional fields, new event kinds) are not breaking, so clients must ignore unknown fields and event kinds.

Version 2 removed the `play`, `discard` and `pass` messages. Send `move` instead, with the same fields inside `move`. A client that still sends them gets `bad_request`.

## Transport

One WebSocket per player at `/ws`. Every frame is a single JSON text message with a `type` field. The server sends `hello` first. A client must not send anything but the messages below; the server answers anything else with `error`.

## Client → server

| `type`        | Fields                                                | Meaning                                                  |
| ------------- | ----------------------------------------------------- | -------------------------------------------------------- |
| `create_room` | `name`, `game?`                                       | Create a room and sit down as host (seat 0). `game` is a game id; omitted or empty means `skipbo`. An unknown id is refused with `bad_request` and creates no room. |
| `join_room`   | `name`, `code`                                        | Join a lobby by its 5-character code (case-insensitive). |
| `rejoin`      | `code`, `token`                                       | Resume a seat after a refresh or dropped connection.     |
| `start_game`  |                                                       | Host only: start with 2–4 players.                       |
| `move`        | `move` (a JSON object)                                | Make a move in the room's game. The shape of `move` depends on the game; see Moves below. Every game's moves go through this message. |
| `rematch`     |                                                       | After a game ends: mark yourself ready for another game. When every connected player is ready (at least 2), the next game starts at once. Repeating it is harmless. |
| `react`       | `reaction`                                            | During a running game: show a quick reaction to everyone. `reaction` is one of `clap`, `wow`, `upside_down`, `nice_one`, `hurry_up` (clients choose the emoji or label). Rate limited per seat (burst of 3, then 1 per second, else `rate_limited`); refused with `not_in_game` outside a running game. A reaction also brings back a seat the server was playing for after timeouts. Never stored or logged. |
| `set_settings` | `settings` (`{stock, tiles, timer}`)                       | Host only, in the lobby: choose the rules for the room. Which settings a game has, and the values they take, depend on the game (`room.game`). Skip-Bo has `settings.stock`, `classic` (30 stock cards, the official rules) or `quick` (15), and `settings.timer`, `off` or `30s` (see Turn timer below). Rummikub has `settings.tiles`, `classic` (14 tiles each to start) or `quick` (10). Its timer values are `off`, `60s` and `120s`. A setting or value of the other game is refused with `bad_request`. The server only checks the shape of `settings` (at most 256 bytes per string, no unknown fields); the room's game decides which fields and values are allowed. Each field may be omitted to keep the room's current value, so a client sends only the rule that changed. Applies to every game in the room, rematches included. `not_host` for anyone else, `game_started` once a game has begun, `bad_request` for a value the game does not allow. Everyone gets the new `room_state`. The server's `-stock-size` testing flag overrides the preset. |
| `resume`      |                                                       | During a game (a no-op otherwise): tell the server you are back after it marked your seat away because of timeouts (see Turn timer). Moves, reactions and rematch requests also count. |
| `leave`       |                                                       | Leave the room. In a lobby the seat is freed; in a game the player forfeits the seat to the server (see `player_left`). |

### Moves

`move` carries the game's own move object. The room passes it on unread; the game decodes it strictly. The protocol only checks that `move` is a JSON object: a missing, `null`, string, array or number `move` is `bad_request`. A move object with an unknown field, a missing field, or a value out of range is `bad_request` too, and changes nothing.

Rummikub moves (`room.game` = `rummikub`), one example per kind. Tiles are the integer ids of [docs/rummikub.md](rummikub.md) (0–105):

```json
{"type":"move","move":{"kind":"play","sets":[[0,13,39],[1,2,3]]}}
{"type":"move","move":{"kind":"draw"}}
{"type":"move","move":{"kind":"pass"}}
```

- `play`: `sets` is the complete new table, one array per set. A run is listed low to high, a group in any order. Every tile that was on the table must still be there, and at least one tile must come from the mover's rack. The sets must also be valid under [docs/rummikub.md](rummikub.md).
- `draw`: takes one tile from the pool and ends the turn. Always allowed instead of playing.
- `pass`: ends the turn. Only allowed when the pool is empty.

A tile id that is neither on the table nor in the mover's rack is refused with a single `illegal_move` message, whether the tile is in the pool or in someone else's rack. A malformed `move` (for example a tile id above 105) is `bad_request`.

Skip-Bo moves (`room.game` = `skipbo`), one example per kind:

```json
{"type":"move","move":{"kind":"play","from":{"kind":"hand","index":2},"to":1}}
{"type":"move","move":{"kind":"play","from":{"kind":"stock"},"to":0}}
{"type":"move","move":{"kind":"play","from":{"kind":"discard","index":3},"to":3}}
{"type":"move","move":{"kind":"discard","handIndex":0,"pile":1}}
{"type":"move","move":{"kind":"pass"}}
```

- `play`: `from: {kind, index?}` as below, and `to` is the build pile (0–3). `from.index` is required for `hand` and `discard`, and left out for `stock`.
- `discard`: `handIndex` is the hand position and `pile` the own discard pile (0–3). It ends the turn.
- `pass`: ends the turn with an empty hand. Only possible when the draw pile is exhausted.

`from.kind` is `hand` (`index` = hand position), `stock` (top card, no `index`) or `discard` (`index` = discard pile, top card). Indexes are zero-based. Clients never send card values: the server looks the card up itself.

Messages are validated strictly: unknown fields, unknown types, missing fields and negative or absurdly large indexes (1024 and up) are rejected with `bad_request`. Move objects are checked by their game the same way. An index that is well-formed but names no such pile or card (for example build pile 7) reaches the engine and is rejected with `illegal_move`.

## Server → client

| `type`       | Fields                                       | When                                                          |
| ------------ | -------------------------------------------- | ------------------------------------------------------------- |
| `hello`      | `version`                                    | Right after connecting.                                       |
| `joined`     | `code`, `token`, `seat`                      | After `create_room`, `join_room` and `rejoin`. **Store the token** (e.g. in `localStorage`); it is the only way to get the seat back. |
| `room_state` | `room`                                       | Whenever the roster or any player's connection state changes. Sent per recipient. |
| `game_state` | `view`, optional `turnMs`                    | After every state change in a running game, per recipient.    |
| `event`      | `kind`, optional `seat`, `pile`, `card`, `reaction` | Hints for animations and toasts; see below.                   |
| `error`      | `code`, `msg`                                | A message was rejected. Sent to the sender only; never changes state. |

### `room_state.room`

`code`, `game` (the game id the room plays, `"skipbo"` or `"rummikub"`), `phase` (`lobby` / `playing` / `finished`), `you` (the recipient's seat), `host` (seat), `minPlayers`, `maxPlayers`, `settings` (the host's rules, see `set_settings`; for Skip-Bo `{stock: "classic" | "quick", timer: "off" | "30s"}`; for Rummikub `{tiles: "classic" | "quick", timer: "off" | "60s" | "120s"}`; `timer` is always sent, and a field the room's game does not have is left out: `stock` for Rummikub, `tiles` for Skip-Bo), and `players[]` of `{seat, name, connected, away, ready}`. `ready` is `true` once the player has asked for a rematch after a game ended (always `false` otherwise). `connected: false` with `away: false` is a player inside the reconnect grace period; `away: true` means the grace period expired, or the player timed out twice in a row (see Turn timer), and the server plays that seat's turns until they return.

### `game_state.view`

The recipient's redacted snapshot; this is the anti-cheat boundary. Its shape depends on the room's game, and `game` tells them apart: `skipbo.View` (`internal/games/skipbo`) or `rummikub.View` (`internal/games/rummikub`). Clients type it as `GameView` in `web/src/protocol/types.ts`. Both carry `game`, `you`, `current`, `winner` and `result`.

#### Skip-Bo view

- `game`: `"skipbo"`. `you`: the recipient's seat. `current`: whose turn it is. `winner`: seat or `null`.
- `build[]`: height of each of the 4 build piles, which is also the number on top (0 = empty). A wild counts as the number it stands for.
- `drawCount`: cards left to draw, including completed piles waiting to be reshuffled.
- `players[]` indexed by seat: `stockCount`, `stockTop` (`null` when empty), `handCount`, `hand` (own cards, otherwise `null`) and `discard` (4 piles, bottom to top, public).
- `result`: `null` while the game is running; once there is a winner, the same value for every recipient (see below).
- Cards are numbers: 1–12, and `0` is a Skip-Bo wild.

#### Rummikub view

- `game`: `"rummikub"`. `you`: the recipient's seat. `current`: whose turn it is. `winner`: seat or `null`.
- `table[]`: every set on the table, in order; each set is a list of tile ids (0–105, see [rummikub.md](rummikub.md)). `[]` when empty.
- `pool`: tiles left in the pool. Its tiles and order are never sent.
- `players[]` indexed by seat: `rackCount`, `rack` (the recipient's own tiles, `[]` when empty; `null` for every other player) and `opened` (the player has made the opening play).
- `result`: as for Skip-Bo, below.

A Rummikub move ends the turn, so `current` moves on after every accepted play, draw or pass (not after the one that ends the game), and the tiles a player has drawn show only in their own `rack`.

#### `result` (stats and awards)

Only present once `winner` is set, and always sent as part of the final `view` (also after a rejoin). It carries counts and, for one award, a single stock card value; it never carries hands or draw-pile order. Rummikub's `result` carries counts and rack totals only, never tiles.

Skip-Bo (`game` = `skipbo`):

- `stats[]` indexed by seat: `cardsPlayed` (plays onto build piles), `stockPlayed`, `discarded`, `wildsPlayed`, `pilesCompleted` (build piles that player took to 12) and `mostInTurn` (most plays in one turn).
- `awards[]` indexed by seat: `{id, value, card?}`. Every seat gets a different `id`; the server picks the assignment, so all clients show the same thing. `value` is the number behind the title (for `stuck`, the number of turns, and `card` the stock card that stayed on top). Clients own the wording and must show a neutral title for an `id` they do not know.
- Award ids: `wild_child`, `combo_king`, `pile_closer`, `fresh_hands`, `architect`, `stock_sprinter`, `clean_desk`, `so_close`, `hoarder`, `leaning_tower`, `cold_hands`, `dragons_hoard`, `discard_dumper`, `stuck`, `wild_on_a_one`, `bottom_of_pile`, `stock_slacker`, `nothing_to_see` and the fallbacks `steady_hand`, `good_sport`, `cool_customer`, `table_regular`. New ids can be added without a version bump.
- `dragons_hoard` (wilds still held in hand) and `cold_hands` (turns on which no card in hand, stock or discard could be played) are derived from hidden hands. `cold_hands` is tallied turn by turn and `dragons_hoard` is read from the final hands; only the resulting counts are sent, and only once `winner` is set. `stuck` sends `card`, the stock card that stayed on top; `0` is a Skip-Bo.

Rummikub (`game` = `rummikub`):

- `reason`: `empty_rack` (the winner emptied their rack) or `blocked` (every player passed in a row with the pool empty; the lowest rack total won).
- `stats[]` indexed by seat: `score` (see "End and score" in [rummikub.md](rummikub.md); the scores of a game sum to 0), `tilesPlayed` (from the rack to the table), `setsLaid` (sets made only of the player's own tiles), `tilesMoved` (table tiles rearranged), `jokersPlayed`, `tilesDrawn`, `mostInTurn` (most tiles played in one turn) and `tilesLeft` (on the rack at the end, a count).
- `awards[]` indexed by seat: `{id, value}`, with no `card`. No two seats share an `id`, and `value` is the number behind the title. The 19 ids are `table_turner`, `big_drop`, `grand_opening`, `joker_juggler`, `long_train`, `set_dresser`, `on_a_roll`, `early_bird`, `almost_there`, `tile_magnet`, `joker_hostage`, `heavy_luggage`, `late_bloomer`, `never_joined`, `wallflower`, and the fallbacks `steady_hand`, `good_sport`, `cool_customer`, `table_regular`. Unknown ids get a neutral title, as for Skip-Bo.

In Skip-Bo, a player's hand is refilled at the start of their own turn, so `handCount` of the player who just discarded is below 5 until their next turn.

Snapshots are complete, not diffs. Clients animate by diffing consecutive snapshots and may use events as hints.

### Events

Events describing a transition are sent immediately **before** the `game_state` that results from it, in the order they happened.

| `kind`                | Fields          | Meaning                                                         |
| --------------------- | --------------- | --------------------------------------------------------------- |
| `card_played`         | `seat`, `pile`, `card` | `card` (0 = wild) went onto build pile `pile`.           |
| `pile_cleared`        | `pile`          | Build pile `pile` reached 12 and was recycled.                  |
| `card_discarded`      | `seat`, `pile`, `card` | `card` went onto the seat's discard pile `pile`; the turn ended. |
| `turn_changed`        | `seat`          | It is now `seat`'s turn.                                        |
| `game_over`           | `seat`          | `seat` won. Skip-Bo: `seat` emptied their stock pile. Rummikub: `seat` emptied their rack, or the game is blocked and `seat` has the lowest rack total. A blocked game can end on any player's pass, so `seat` is not necessarily the one who passed. |
| `player_disconnected` | `seat`          | Connection lost; the grace period started.                      |
| `player_reconnected`  | `seat`          | The seat is connected again.                                    |
| `player_away`         | `seat`          | The grace period expired, or the player timed out twice in a row; the server now plays this seat's turns. |
| `player_left`         | `seat`          | The player left the game for good.                              |
| `turn_timeout`        | `seat`          | `seat` ran out of time; the server played their turn (see Turn timer). |
| `reaction`            | `seat`, `reaction` | `seat` sent a quick reaction (see `react`). Sent to everyone including the sender, on its own: no `game_state` follows, so clients must not treat it as part of a snapshot. |
| `tiles_played`        | `seat`, `count` | Rummikub: `seat` put `count` tiles from its rack on the table. The tile values are not in the event. |
| `tile_drawn`          | `seat`          | Rummikub: `seat` drew a tile from the pool. Never carries the tile; only the owner sees it, in its own rack. |
| `turn_passed`         | `seat`          | Rummikub: `seat` passed (the pool was empty). |

### Turn timer

With `settings.timer` = `30s` (Skip-Bo), every turn lasts 30 seconds and the clock restarts after every card played or discarded. With `60s` or `120s` (Rummikub only), every turn lasts that long. The clock covers the whole turn, including the time spent arranging tiles, and restarts only when the next turn starts, since every Rummikub move ends a turn. `game_state.turnMs` is the time left in the current turn in milliseconds; clients count down from the moment they receive it (device clocks need not agree) and treat a missing `turnMs` as "no timer". When the time runs out the server announces `turn_timeout` and plays the turn like it does for an away seat. Skip-Bo: it discards the first hand card on the first discard pile, or passes with an empty hand. Rummikub: it draws one tile, or passes when the pool is empty, and `tile_drawn` or `turn_passed` follows. Rearranging that was not submitted is lost; there is no 3-tile penalty. The clock keeps running while a player is disconnected. If every player in a game is away after timeouts the clock stops, and the room is closed after the server's idle timeout (10 minutes by default) like a room nobody is connected to; a player who is back before that restarts it. After a game ends, a connected player who is away still holds their seat in the rematch: the others wait for them to ask for it, or the host starts it without waiting. Two timeouts in a row mark the seat `away` (`player_away`), after which the server plays that seat's turns at once until the player is back: a move, a reaction, a rematch request or `resume`, or a rejoin.

### Error codes

| `code`                | Meaning                                                    |
| --------------------- | ---------------------------------------------------------- |
| `bad_request`         | Malformed, unknown or invalid message.                     |
| `rate_limited`        | Too many messages; slow down.                              |
| `invalid_name`        | Nickname empty, too long or taken in this room.            |
| `room_not_found`      | No room with that code.                                    |
| `room_full`           | The room already has 4 players.                            |
| `game_started`        | The room is no longer in the lobby.                        |
| `not_in_room`         | The message needs a room and the connection has none.      |
| `already_in_room`     | The connection already has a seat.                         |
| `not_host`            | Only the host can do that.                                 |
| `not_enough_players`  | Fewer than 2 players.                                      |
| `not_in_game`         | No game is running.                                        |
| `not_your_turn`       | Out-of-turn move.                                          |
| `illegal_move`        | The engine rejected the move (`msg` says why).             |
| `bad_token`           | `rejoin` with an unknown token, or the room is gone.       |
| `too_many_rooms`      | The server is at its room limit.                           |
| `server_busy`         | The server is shutting down or could not start the game.   |

## Lifecycle

1. Connect to `/ws`; receive `hello`.
2. `create_room` / `join_room` → `joined` + `room_state`. Everyone in the room gets a fresh `room_state` on every roster change.
3. Host sends `start_game` → every player gets `room_state` (phase `playing`) and `game_state`.
4. Players send `move`; each accepted move produces events followed by a `game_state` for everyone.
5. When a game ends (`game_over`, phase `finished`) each player may send `rematch` to opt in; every opt-in produces a `room_state` (phase still `finished`) whose `players[].ready` shows who has. Once every player who still holds a seat is ready, and there are at least 2, the room deals a new game straight away: `room_state` with phase `playing`, then `game_state`, with no lobby step. The host may instead send `start_game` while phase is `finished` to start with the players who are ready now (`not_enough_players` if fewer than 2). A player whose connection dropped keeps their seat for the grace period and is waited for; once it expires (`away: true`, no connection) the room stops waiting. A connected player the server marked away after timeouts still holds their seat and is waited for until they ask for the rematch. Seats that left or are away, and players who had not opted in when the host started, lose their seat: connected ones receive an `error` with code `bad_token`, and their token stops working. Remaining players keep their order, so seats can renumber. Reconnect tokens of the remaining players keep working across games.
   The first turn rotates: the player who took the first turn of the previous game is skipped and the next remaining seat clockwise goes first. (The very first game of a room starts with a random seat.)
6. On refresh or reconnect, open a new socket and send `rejoin` with the stored `code` and `token`. The server answers `joined`, `room_state` and, in a game, `game_state`.

## Disconnects and cleanup

- A dropped connection keeps its seat for a grace period (server flag `-grace`, default 1 minute). Others see `connected: false` in `room_state` and, in a game, a `player_disconnected` event.
- `rejoin` with the stored token restores the seat at any time while the room exists; a connection still attached to that seat is closed. In a lobby the seat is freed once the grace period ends, so the token stops working.
- In a game, when the grace period ends the seat is `away` (`player_away`): the server plays its turns (Skip-Bo: it discards the first hand card on the first discard pile, or passes with an empty hand; Rummikub: it draws one tile, or passes when the pool is empty) until the player rejoins. `leave` during a game forfeits the seat the same way, at once (`player_left`), and the token stops working.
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

| File                  | Content                                                             |
| --------------------- | ------------------------------------------------------------------- |
| `hello.json`          | `hello`                                                             |
| `joined.json`         | `joined`                                                            |
| `lobby.json`          | `room_state`, lobby with 3 players, recipient is seat 1             |
| `disconnected.json`   | `room_state` mid-game: one player in the grace period, one away     |
| `game-2p.json`, `game-3p.json`, `game-4p.json` | `game_state` mid-game, recipient is seat 0 |
| `pile-cleared.json`   | `game_state` right after a build pile reached 12                    |
| `game-over.json`      | `game_state` with a winner, recipient is the loser (seat 1)         |
| `game-over-4p.json`   | `game_state` of a finished 4-player game, with awards and stats     |
| `events.json`         | array with one `event` of every kind                                |
| `error.json`          | `error`                                                             |
| `rummikub-lobby.json` | `room_state`, Rummikub lobby with 3 players, `quick` tiles and a `60s` timer; recipient is seat 1 |
| `rummikub-start.json` | `game_state`, just dealt, empty table, 2 players; recipient is seat 0 |
| `rummikub-2p.json`, `rummikub-3p.json`, `rummikub-4p.json` | `game_state` mid-game, at least 2 sets on the table; seat 0 has opened and is on turn |
| `rummikub-full.json`  | `game_state`, 4 players, still running, at least 15 sets on the table with a joker among them; recipient is seat 0 |
| `rummikub-over.json`  | `game_state`, 4 players, finished with `reason` `empty_rack`; recipient is seat 0 |
| `rummikub-blocked.json` | `game_state`, 2 players, finished with `reason` `blocked`; recipient is seat 0 |

The Rummikub game fixtures are real server output from games the bot in `internal/games/rummikub/rummikubtest` played: the first seed (counting from 0) that meets each condition. `TestRummikubFixturesShowOnlyTheRecipientsRack` checks that only the recipient's rack is visible.
