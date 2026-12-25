import type { GameEvent } from '../../net/store'
import type { SoundCue, SoundKind } from '../../sound/sounds'

/** A big play is not a drum roll. */
const MAX_CLICKS = 5

/**
 * One cue per snapshot: the tiles that moved, followed by the chime when it is
 * now your turn. Without the follow-up, a two-player game would never hear the
 * other player, whose every move hands you the turn.
 */
export function soundsFor(events: GameEvent[], you: number): SoundCue | null {
  const turn = events.some((e) => e.kind === 'turn_changed' && e.seat === you)
  const then: SoundKind | undefined = turn ? 'turn' : undefined
  const played = events.find((e) => e.kind === 'tiles_played')
  if (played) {
    const times = Math.max(1, Math.min(played.count ?? 1, MAX_CLICKS))
    return { kind: 'wood', times, then }
  }
  if (events.some((e) => e.kind === 'tile_drawn')) return { kind: 'draw', then }
  return turn ? { kind: 'turn' } : null
}
