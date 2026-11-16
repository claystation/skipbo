import { eventFixtures, fixtures } from './fixtures'
import { PROTOCOL_VERSION, type ServerMessage } from './types'

const types: ServerMessage['type'][] = [
  'hello',
  'joined',
  'room_state',
  'game_state',
  'event',
  'error',
]

describe('protocol fixtures', () => {
  it('are all known server messages', () => {
    for (const msg of [...Object.values(fixtures), ...eventFixtures]) {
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
      const { view } = msg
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
})
