import { eventFixtures, fixtures, rummikubFixtures } from './fixtures'
import {
  PROTOCOL_VERSION,
  type RummikubView,
  type ServerMessage,
  type SkipboView,
} from './types'

const types: ServerMessage['type'][] = [
  'hello',
  'joined',
  'room_state',
  'game_state',
  'event',
  'error',
]

/** The Rummikub view of a fixture, which must be a game_state. */
function rummikubView(key: string): RummikubView {
  const msg = rummikubFixtures[key]
  if (msg.type !== 'game_state') throw new Error(`${key} is not game_state`)
  if (msg.view.game !== 'rummikub') throw new Error(`${key} is not rummikub`)
  return msg.view
}

describe('protocol fixtures', () => {
  it('are all known server messages', () => {
    for (const msg of [
      ...Object.values(fixtures),
      ...Object.values(rummikubFixtures),
      ...eventFixtures,
    ]) {
      expect(types).toContain(msg.type)
    }
  })

  it('hello announces the current protocol version', () => {
    const msg = fixtures.hello
    if (msg.type !== 'hello') throw new Error('not hello')
    expect(msg.version).toBe(PROTOCOL_VERSION)
  })

  it('game views are consistent', () => {
    for (const [players, key] of [
      [2, 'game2p'],
      [3, 'game3p'],
      [4, 'game4p'],
    ] as const) {
      const msg = fixtures[key]
      if (msg.type !== 'game_state') throw new Error(`${key} is not game_state`)
      const view = msg.view as SkipboView
      expect(view.players).toHaveLength(players)
      expect(view.build).toHaveLength(4)
      view.players.forEach((p, seat) => {
        expect(p.discard).toHaveLength(4)
        // Only the viewer's own hand is visible.
        if (seat === view.you) expect(p.hand).toHaveLength(p.handCount)
        else expect(p.hand).toBeNull()
      })
    }
  })

  it('game over names a winner', () => {
    const msg = fixtures.gameOver
    if (msg.type !== 'game_state') throw new Error('not game_state')
    expect(msg.view.winner).toBe(0)
  })

  it('rummikub lobby is a Rummikub room with quick tiles and a 60s timer', () => {
    const msg = rummikubFixtures.lobby
    if (msg.type !== 'room_state') throw new Error('not room_state')
    expect(msg.room.game).toBe('rummikub')
    expect(msg.room.phase).toBe('lobby')
    expect(msg.room.players).toHaveLength(3)
    expect(msg.room.settings).toEqual({ tiles: 'quick', timer: '60s' })
  })

  it('rummikub views show only the recipient rack', () => {
    for (const key of ['start', '2p', '3p', '4p', 'full', 'over', 'blocked']) {
      const view = rummikubView(key)
      view.players.forEach((p, seat) => {
        if (seat === view.you) {
          expect(p.rack).toHaveLength(p.rackCount)
        } else {
          expect(p.rack).toBeNull()
        }
      })
    }
  })

  it('rummikub mid-game views have seat 0 opened and on turn', () => {
    for (const key of ['2p', '3p', '4p']) {
      const view = rummikubView(key)
      expect(view.players[0].opened).toBe(true)
      expect(view.current).toBe(0)
      expect(view.winner).toBeNull()
      expect(view.table.length).toBeGreaterThanOrEqual(2)
    }
  })

  it('rummikub full table has 15 sets and a joker, and the game still runs', () => {
    const view = rummikubView('full')
    expect(view.winner).toBeNull()
    expect(view.table.length).toBeGreaterThanOrEqual(15)
    expect(view.table.flat().some((t) => t >= 104)).toBe(true)
  })

  it('rummikub over ends with an emptied rack', () => {
    const view = rummikubView('over')
    expect(view.players).toHaveLength(4)
    expect(view.winner).toBe(0)
    expect(view.result?.reason).toBe('empty_rack')
  })

  it('rummikub blocked ends blocked with two players', () => {
    const view = rummikubView('blocked')
    expect(view.players).toHaveLength(2)
    expect(view.result?.reason).toBe('blocked')
    expect(view.result?.stats).toHaveLength(2)
  })
})
