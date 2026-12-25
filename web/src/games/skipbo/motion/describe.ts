import type { GameEvent } from '../../../net/store'

const cardName = (c?: number) => (c === 0 ? 'a Skip-Bo' : String(c))

/** Plain-language account of an event, for live regions and the reduced-motion fallback. */
export function describeEvent(
  ev: GameEvent,
  nameOf: (seat: number) => string,
  you: number,
): string | null {
  const who =
    ev.seat === undefined ? '' : ev.seat === you ? 'You' : nameOf(ev.seat)
  const pile = (ev.pile ?? 0) + 1
  switch (ev.kind) {
    case 'card_played':
      return `${who} played ${cardName(ev.card)} on build pile ${pile}`
    case 'card_discarded':
      return `${who} discarded ${cardName(ev.card)} on discard pile ${pile}`
    case 'pile_cleared':
      return `Build pile ${pile} is complete`
    case 'turn_changed':
      return ev.seat === you ? 'Your turn' : `${who}’s turn`
    case 'game_over':
      return ev.seat === you ? 'You win!' : `${who} wins!`
    case 'player_disconnected':
      return `${who} lost connection`
    case 'player_reconnected':
      return `${who} is back`
    case 'player_away':
      return `${who} is away; the server plays their turns`
    case 'player_left':
      return `${who} left the game`
    case 'turn_timeout':
      return ev.seat === you ? 'You ran out of time' : `${who} ran out of time`
    case 'reaction':
      return null // shown and announced by the reaction bubbles, not the event toasts
    default:
      return null // unknown kinds are ignored (additive protocol changes)
  }
}
