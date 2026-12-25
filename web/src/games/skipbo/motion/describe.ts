import type { GameEvent } from '../../../net/store'
import {
  actor,
  describeEvent as describeShared,
} from '../../../motion/describe'

const cardName = (c?: number) => (c === 0 ? 'a Skip-Bo' : String(c))

/** The Skip-Bo events in plain language; the rest is worded for every game alike. */
export function describeEvent(
  ev: GameEvent,
  nameOf: (seat: number) => string,
  you: number,
): string | null {
  const who = actor(ev, nameOf, you)
  const pile = (ev.pile ?? 0) + 1
  switch (ev.kind) {
    case 'card_played':
      return `${who} played ${cardName(ev.card)} on build pile ${pile}`
    case 'card_discarded':
      return `${who} discarded ${cardName(ev.card)} on discard pile ${pile}`
    case 'pile_cleared':
      return `Build pile ${pile} is complete`
    default:
      return describeShared(ev, nameOf, you)
  }
}
