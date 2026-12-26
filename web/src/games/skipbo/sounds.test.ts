import type { GameEvent } from '../../net/store'
import { soundsFor } from './sounds'

const ev = (kind: string, seat = 0): GameEvent =>
  ({ type: 'event', kind, seat }) as GameEvent

describe('Skip-Bo sounds', () => {
  it('prefers a pile clear over a turn change over a plain card', () => {
    const cue = (events: GameEvent[]) => soundsFor(events, 0)?.kind ?? null
    expect(cue([ev('card_played'), ev('pile_cleared')])).toBe('clear')
    expect(cue([ev('card_played'), ev('turn_changed', 0)])).toBe('turn')
    expect(cue([ev('card_played'), ev('turn_changed', 1)])).toBe('card')
    expect(cue([ev('turn_changed', 1)])).toBeNull()
  })
})
