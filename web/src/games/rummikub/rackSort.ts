import { useState } from 'react'
import type { TileId } from '../../protocol/types'
import { isJoker } from './tiles'

export type RackSort = 'runs' | 'groups'

const STORAGE_KEY = 'rummikub.rackSort'

// Both copies of a tile are 52 apart; within one copy the ids go colour by
// colour, 13 numbers each (see tiles.ts).
function rank(id: TileId, sort: RackSort): number {
  if (isJoker(id)) return Number.MAX_SAFE_INTEGER
  const face = id % 52
  return sort === 'runs' ? face : (face % 13) * 4 + Math.floor(face / 13)
}

/** Runs: by colour, then number. Groups: by number, then colour. Jokers last. */
export function sortRack(tiles: readonly TileId[], sort: RackSort): TileId[] {
  return [...tiles].sort((a, b) => rank(a, sort) - rank(b, sort) || a - b)
}

function load(): RackSort {
  try {
    return sessionStorage.getItem(STORAGE_KEY) === 'groups' ? 'groups' : 'runs'
  } catch {
    return 'runs'
  }
}

/** The chosen sort order, remembered for the session. */
export function useRackSort(): [RackSort, (sort: RackSort) => void] {
  const [sort, setSort] = useState(load)
  return [
    sort,
    (next) => {
      setSort(next)
      try {
        sessionStorage.setItem(STORAGE_KEY, next)
      } catch {
        // Storage can be blocked; the choice then lasts as long as the rack.
      }
    },
  ]
}
