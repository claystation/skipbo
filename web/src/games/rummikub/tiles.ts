import type { TileId } from '../../protocol/types'

export type TileColour = 'black' | 'blue' | 'orange' | 'red'

// Ids as in internal/games/rummikub/tile.go (see docs/rummikub.md).
const COLOURS: readonly TileColour[] = ['black', 'blue', 'orange', 'red']
const MAX_VALUE = 13
const NUMBERED = 104
export const TILE_COUNT = 106

function isNumbered(id: TileId): boolean {
  return Number.isInteger(id) && id >= 0 && id < NUMBERED
}

export function isJoker(id: TileId): boolean {
  return Number.isInteger(id) && id >= NUMBERED && id < TILE_COUNT
}

/** null for a joker or an unknown id. */
export function colourOf(id: TileId): TileColour | null {
  if (!isNumbered(id)) return null
  return COLOURS[Math.floor((id % (COLOURS.length * MAX_VALUE)) / MAX_VALUE)]
}

/** The number on the tile, 1-13; null for a joker or an unknown id. */
export function valueOf(id: TileId): number | null {
  return isNumbered(id) ? (id % MAX_VALUE) + 1 : null
}

export function tileName(id: TileId): string {
  return isJoker(id) ? 'joker' : `${colourOf(id)} ${valueOf(id)}`
}
