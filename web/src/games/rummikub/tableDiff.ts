import { useState } from 'react'
import type { RummikubView, TileId } from '../../protocol/types'

/** The tiles on the table `next` that were not on the table `prev`. */
export function newTiles(
  prev: readonly (readonly TileId[])[],
  next: readonly (readonly TileId[])[],
): TileId[] {
  const before = new Set(prev.flat())
  return next.flat().filter((id) => !before.has(id))
}

type Turn = Pick<RummikubView, 'table' | 'current' | 'you'>

const NONE: ReadonlySet<TileId> = new Set()

/**
 * The tiles another player put on the table in the last turn. They stay until
 * the next turn ends. Empty on the first snapshot, which has no "before".
 */
export function useLastPlayed(view: Turn): ReadonlySet<TileId> {
  const [memory, setMemory] = useState({ view, played: NONE })
  if (memory.view === view) return memory.played
  const prev = memory.view
  const added = newTiles(prev.table, view.table)
  let played = memory.played
  // A winning play ends the game without moving the turn on.
  if (prev.current !== view.current || added.length > 0)
    played = prev.current === view.you ? NONE : new Set(added)
  setMemory({ view, played })
  return played
}
