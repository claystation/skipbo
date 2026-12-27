import type { GameEvent } from '../../net/store'
import type { SoundCue } from '../../sound/sounds'

/** One cue per snapshot: the most notable thing that happened wins. */
export function soundsFor(events: GameEvent[], you: number): SoundCue | null {
  if (events.some((e) => e.kind === 'pile_cleared')) return { kind: 'clear' }
  if (events.some((e) => e.kind === 'turn_changed' && e.seat === you))
    return { kind: 'turn' }
  if (
    events.some((e) => e.kind === 'card_played' || e.kind === 'card_discarded')
  )
    return { kind: 'card' }
  return null
}
