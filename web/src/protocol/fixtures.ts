import disconnected from './fixtures/disconnected.json'
import error from './fixtures/error.json'
import events from './fixtures/events.json'
import game2p from './fixtures/game-2p.json'
import gameTimed from './fixtures/game-timed.json'
import game3p from './fixtures/game-3p.json'
import game4p from './fixtures/game-4p.json'
import gameOver from './fixtures/game-over.json'
import gameOver4p from './fixtures/game-over-4p.json'
import hello from './fixtures/hello.json'
import joined from './fixtures/joined.json'
import lobby from './fixtures/lobby.json'
import pileCleared from './fixtures/pile-cleared.json'
import rummikub2p from './fixtures/rummikub-2p.json'
import rummikub3p from './fixtures/rummikub-3p.json'
import rummikub4p from './fixtures/rummikub-4p.json'
import rummikubBlocked from './fixtures/rummikub-blocked.json'
import rummikubFull from './fixtures/rummikub-full.json'
import rummikubLobby from './fixtures/rummikub-lobby.json'
import rummikubOver from './fixtures/rummikub-over.json'
import rummikubStart from './fixtures/rummikub-start.json'
import type { ServerMessage } from './types'

// Real server output for every screen state; see docs/protocol.md.
// JSON imports widen string literals, hence the casts.
export const fixtures = {
  hello,
  joined,
  lobby,
  disconnected,
  game2p,
  gameTimed,
  game3p,
  game4p,
  pileCleared,
  gameOver,
  gameOver4p,
  error,
} as unknown as Record<string, ServerMessage>

/**
 * Rummikub screen states, kept apart from `fixtures` so that code which walks
 * the Skip-Bo set never meets them. Each game state is the recipient's view, seat 0.
 */
export const rummikubFixtures = {
  lobby: rummikubLobby,
  start: rummikubStart,
  '2p': rummikub2p,
  '3p': rummikub3p,
  '4p': rummikub4p,
  full: rummikubFull,
  over: rummikubOver,
  blocked: rummikubBlocked,
} as unknown as Record<string, ServerMessage>

/** One event of every kind. */
export const eventFixtures = events as unknown as Extract<
  ServerMessage,
  { type: 'event' }
>[]
