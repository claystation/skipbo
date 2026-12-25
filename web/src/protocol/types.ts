// Wire types for the Clays Spellen Planeet WebSocket protocol, version 2.
// Mirrors internal/protocol/protocol.go; docs/protocol.md is the spec.
// Fixtures in ./fixtures are real server output and are checked against the
// Go types by `go test ./internal/protocol`.

export const PROTOCOL_VERSION = 2

/** 1-12, or 0 for a Skip-Bo wild. */
export type Card = number

/** The games a room can play (see docs/PLATFORM.md). */
export type GameId = 'skipbo' | 'rummikub'

/** 0-105; see docs/rummikub.md for what an id means. */
export type TileId = number

// ---- client → server ----

export type CardSource =
  | { kind: 'hand'; index: number }
  | { kind: 'stock' }
  | { kind: 'discard'; index: number }

export type ClientMessage =
  /** `game` is optional: omitted means Skip-Bo. */
  | { type: 'create_room'; name: string; game?: GameId }
  | { type: 'join_room'; name: string; code: string }
  | { type: 'rejoin'; code: string; token: string }
  | { type: 'start_game' }
  | { type: 'move'; move: SkipboMove | RummikubMove }
  | { type: 'rematch' }
  | { type: 'react'; reaction: ReactionId }
  | { type: 'set_settings'; settings: Partial<RoomSettings> }
  | { type: 'resume' }
  | { type: 'leave' }

/**
 * A Skip-Bo move, the `move` field of a `move` message. The server checks it
 * with the engine; see docs/protocol.md.
 */
export type SkipboMove =
  | { kind: 'play'; from: CardSource; to: number }
  | { kind: 'discard'; handIndex: number; pile: number }
  | { kind: 'pass' }

/**
 * A Rummikub move, the `move` field of a `move` message. A run is listed low to
 * high; a group in any order. See docs/protocol.md and docs/rummikub.md.
 */
export type RummikubMove =
  { kind: 'play'; sets: TileId[][] } | { kind: 'draw' } | { kind: 'pass' }

/** Quick reactions a player can send during a game; see docs/protocol.md. */
export const REACTION_IDS = [
  'clap',
  'wow',
  'upside_down',
  'nice_one',
  'hurry_up',
] as const
export type ReactionId = (typeof REACTION_IDS)[number]

/** The stock-size presets a host can pick: classic = 30 stock cards, quick = 15. */
export type StockPreset = 'classic' | 'quick'

/** Rummikub tile set: classic = 14 tiles each to start, quick = 10. */
export type TilesPreset = 'classic' | 'quick'

/**
 * Turn timer: off, or seconds per turn. 30s is Skip-Bo only and restarts after
 * every card; 60s and 120s are Rummikub only.
 */
export type TimerPreset = 'off' | '30s' | '60s' | '120s'

/**
 * The rules the host chose; they apply to every game in the room, rematches included.
 * Which fields a game has depends on the game: `stock` is absent for a game without
 * a stock setting. A missing `stock` means `classic`.
 */
export interface RoomSettings {
  stock?: StockPreset
  /** Rummikub only; absent for other games. */
  tiles?: TilesPreset
  timer: TimerPreset
}

// ---- server → client ----

export type RoomPhase = 'lobby' | 'playing' | 'finished'

export interface RoomPlayer {
  seat: number
  name: string
  connected: boolean
  /** Disconnected for longer than the grace period: the server plays this seat's turns. */
  away: boolean
  /** After a game ends: the player has asked for a rematch. */
  ready: boolean
}

export interface Room {
  code: string
  /** Which game the room plays. */
  game: GameId
  phase: RoomPhase
  /** The recipient's own seat. */
  you: number
  /** Seat of the host, the only player who can start the game. */
  host: number
  minPlayers: number
  maxPlayers: number
  players: RoomPlayer[]
  settings: RoomSettings
}

export interface SkipboPlayerView {
  stockCount: number
  /** null when the stock pile is empty. */
  stockTop: Card | null
  handCount: number
  /** The recipient's own hand; null for every other player. */
  hand: Card[] | null
  /** One array per discard pile, bottom to top. */
  discard: Card[][]
}

/** Counts for one Skip-Bo player, shown on the game-over screen. */
export interface SkipboStats {
  /** Cards played onto build piles, from any source. */
  cardsPlayed: number
  stockPlayed: number
  discarded: number
  wildsPlayed: number
  /** Build piles this player took to 12. */
  pilesCompleted: number
  /** Most plays in a single turn. */
  mostInTurn: number
}

/**
 * The title a player earned. No two seats share an `id`. Unknown ids can
 * appear (new awards are additive), so render a neutral title for them.
 */
export interface Award {
  id: string
  /** The number behind the title, e.g. wilds played. */
  value: number
  /** For `stuck`: the stock card that stayed on top. */
  card?: Card
}

/** Recap of a finished Skip-Bo game; both arrays are indexed by seat. */
export interface SkipboResult {
  stats: SkipboStats[]
  awards: Award[]
}

export interface SkipboView {
  /** Which game this view belongs to. */
  game: 'skipbo'
  /** The recipient's seat. */
  you: number
  players: SkipboPlayerView[]
  /** Height of each build pile, which is also its top number (0 = empty). */
  build: number[]
  drawCount: number
  /** Seat whose turn it is. */
  current: number
  /** Winning seat, or null while the game is running. */
  winner: number | null
  /** Stats and awards; null until the game has a winner. */
  result: SkipboResult | null
}

export interface RummikubPlayerView {
  rackCount: number
  /** The recipient's own rack (possibly empty); null for every other player. */
  rack: TileId[] | null
  /** Has made the opening play. */
  opened: boolean
}

/** Counts for one Rummikub player, shown on the game-over screen. */
export interface RummikubStats {
  score: number
  /** Tiles from the rack to the table. */
  tilesPlayed: number
  /** Sets made only of own rack tiles. */
  setsLaid: number
  /** Table tiles rearranged. */
  tilesMoved: number
  /** Jokers played from the rack. */
  jokersPlayed: number
  tilesDrawn: number
  /** Most tiles played in one turn. */
  mostInTurn: number
  /** On the rack at the end. */
  tilesLeft: number
}

/** Recap of a finished Rummikub game; both arrays are indexed by seat. */
export interface RummikubResult {
  /** An emptied rack, or every player passing in a row with the pool empty. */
  reason: 'empty_rack' | 'blocked'
  stats: RummikubStats[]
  awards: Award[]
}

export interface RummikubView {
  /** Which game this view belongs to. */
  game: 'rummikub'
  /** The recipient's seat. */
  you: number
  players: RummikubPlayerView[]
  /** Every set on the table, in order; [] when empty. */
  table: TileId[][]
  /** Tiles left in the pool. */
  pool: number
  /** Seat whose turn it is. */
  current: number
  /** Winning seat, or null while the game is running. */
  winner: number | null
  /** Stats and awards; null until the game has a winner. */
  result: RummikubResult | null
}

/** A game's view; the `game` field tells them apart. */
export type GameView = SkipboView | RummikubView

export type EventKind =
  | 'card_played'
  | 'card_discarded'
  | 'pile_cleared'
  | 'turn_changed'
  | 'game_over'
  | 'player_disconnected'
  | 'player_reconnected'
  | 'player_away'
  | 'player_left'
  | 'reaction'
  | 'turn_timeout'
  | 'tiles_played'
  | 'tile_drawn'
  | 'turn_passed'

export type ErrorCode =
  | 'bad_request'
  | 'rate_limited'
  | 'invalid_name'
  | 'room_not_found'
  | 'room_full'
  | 'game_started'
  | 'not_in_room'
  | 'already_in_room'
  | 'not_host'
  | 'not_enough_players'
  | 'not_in_game'
  | 'not_your_turn'
  | 'illegal_move'
  | 'bad_token'
  | 'too_many_rooms'
  | 'server_busy'

export type ServerMessage =
  | { type: 'hello'; version: number }
  | { type: 'joined'; code: string; token: string; seat: number }
  | { type: 'room_state'; room: Room }
  | {
      type: 'game_state'
      view: GameView
      /** Milliseconds left in the current turn; absent without a turn timer. */
      turnMs?: number
    }
  | {
      type: 'event'
      kind: EventKind
      seat?: number
      /** Build pile for card_played/pile_cleared, discard pile for card_discarded. */
      pile?: number
      card?: Card
      /** For kind 'tiles_played': how many tiles the seat put on the table. */
      count?: number
      /** For kind 'reaction'; `seat` is the sender. */
      reaction?: ReactionId
    }
  | { type: 'error'; code: ErrorCode; msg: string }
