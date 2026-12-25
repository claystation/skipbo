import type { GameEvent } from '../net/store'

/**
 * Plain-language account of the events every game has, for live regions and
 * the reduced-motion fallback. A game words its own kinds and falls back here.
 */
export function describeEvent(
  ev: GameEvent,
  nameOf: (seat: number) => string,
  you: number,
): string | null {
  const who = actor(ev, nameOf, you)
  switch (ev.kind) {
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

/** The subject of a sentence about an event: "You", a name, or nothing. */
export function actor(
  ev: GameEvent,
  nameOf: (seat: number) => string,
  you: number,
): string {
  if (ev.seat === undefined) return ''
  return ev.seat === you ? 'You' : nameOf(ev.seat)
}
