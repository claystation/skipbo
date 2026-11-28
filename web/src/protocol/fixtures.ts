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

/** One event of every kind. */
export const eventFixtures = events as unknown as Extract<
  ServerMessage,
  { type: 'event' }
>[]
