import { actor, describeEvent as describeShared } from '../../motion/describe'
import type { GameEvent } from '../../net/store'
import type { TileId } from '../../protocol/types'
import { isJoker, tileName } from './tiles'

/** "a red 7", "an orange 2", "a joker". */
function aTile(id: TileId): string {
  const name = tileName(id)
  const article = !isJoker(id) && name.startsWith('o') ? 'an' : 'a'
  return `${article} ${name}`
}

/**
 * The Rummikub events in plain language; the rest is worded for every game
 * alike. `drawn` is the tile that arrived in your own rack: an event never
 * carries it, and another player's is unknown.
 */
export function describeEvent(
  ev: GameEvent,
  nameOf: (seat: number) => string,
  you: number,
  drawn?: TileId,
): string | null {
  const who = actor(ev, nameOf, you)
  switch (ev.kind) {
    case 'tiles_played': {
      const n = ev.count ?? 0
      return `${who} played ${n} ${n === 1 ? 'tile' : 'tiles'}`
    }
    case 'tile_drawn':
      return ev.seat === you && drawn !== undefined
        ? `${who} drew ${aTile(drawn)}`
        : `${who} drew a tile`
    case 'turn_passed':
      return `${who} passed`
    default:
      return describeShared(ev, nameOf, you)
  }
}
