import type { RummikubView, TileId } from '../../protocol/types'
import { arrange, evaluate } from './sets'

// The turn as the player rearranges it locally; nothing is sent until Play.
// The server stays the judge: check() only mirrors its refusals.

export interface Draft {
  sets: TileId[][]
  rack: TileId[]
  /** Tiles that came from the rack this turn; only these may go back. */
  placed: ReadonlySet<TileId>
}

export type Target =
  { kind: 'set'; index: number } | { kind: 'new' } | { kind: 'rack' }

export type CheckCode =
  'nothing_placed' | 'invalid_sets' | 'table_changed' | 'opening_points'

export type CheckResult =
  | { ok: true; sets: TileId[][] }
  | { ok: false; reason: string; invalid: number[]; code?: CheckCode }

export function startDraft(view: RummikubView): Draft {
  return {
    sets: view.table.map((set) => [...set]),
    rack: [...(view.players[view.you]?.rack ?? [])],
    placed: new Set(),
  }
}

/**
 * What is left of a set after taking tiles out. A run breaks in two where a
 * tile leaves its middle.
 */
function remainder(set: TileId[], moving: ReadonlySet<TileId>): TileId[][] {
  if (!set.some((t) => moving.has(t))) return [set]
  if (evaluate(set).kind !== 'run') {
    const rest = set.filter((t) => !moving.has(t))
    return rest.length > 0 ? [rest] : []
  }
  const parts: TileId[][] = [[]]
  for (const tile of set) {
    if (moving.has(tile)) parts.push([])
    else parts[parts.length - 1].push(tile)
  }
  return parts.filter((part) => part.length > 0)
}

/** The set, or two sets, that result from adding tiles to a set. */
function insert(set: TileId[], tiles: TileId[]): TileId[][] {
  const merged = arrange([...set, ...tiles])
  if (
    evaluate(merged).kind === 'invalid' &&
    tiles.length === 1 &&
    evaluate(set).kind === 'run'
  ) {
    // Split at the tile of the same number: 3-4-5-6-7 plus a 5.
    for (let i = 0; i < set.length; i++) {
      const left = set.slice(0, i + 1)
      const right = [tiles[0], ...set.slice(i + 1)]
      if (evaluate(left).kind === 'run' && evaluate(right).kind === 'run') {
        return [left, right]
      }
    }
  }
  return [merged]
}

/**
 * Moves tiles from the sets or the rack to a target. A set index counts the
 * sets as they are before the move. Returns d itself when nothing changes.
 */
export function moveTiles(d: Draft, tiles: TileId[], to: Target): Draft {
  const target = to.kind === 'set' ? d.sets[to.index] : undefined
  if (to.kind === 'set' && !target) return d

  const inSets = new Set(d.sets.flat())
  const inRack = new Set(d.rack)
  const selected = [...new Set(tiles)].filter((t) => {
    // Only tiles placed this turn can go back to the rack.
    if (to.kind === 'rack') return inSets.has(t) && d.placed.has(t)
    // Tiles already in the target stay where they are.
    return (inSets.has(t) || inRack.has(t)) && !target?.includes(t)
  })
  if (selected.length === 0) return d

  const moving = new Set(selected)
  const sets = d.sets.flatMap((set) =>
    set === target ? insert(set, selected) : remainder(set, moving),
  )
  if (to.kind === 'new') sets.push(arrange(selected))

  const rack = d.rack.filter((t) => !moving.has(t))
  const placed = new Set(d.placed)
  if (to.kind === 'rack') {
    rack.push(...selected)
    selected.forEach((t) => placed.delete(t))
  } else {
    selected.filter((t) => inRack.has(t)).forEach((t) => placed.add(t))
  }
  return { sets, rack, placed }
}

/** Whether set is one of the table's sets, in the same order (as the server compares). */
function isOldSet(set: TileId[], view: RummikubView): boolean {
  return view.table.some(
    (old) => old.length === set.length && old.every((t, i) => t === set[i]),
  )
}

/** What the draft counts towards the opening: the points of every changed or new set. */
export function draftOpeningPoints(d: Draft, view: RummikubView): number {
  return d.sets
    .filter((set) => !isOldSet(set, view))
    .reduce((total, set) => total + evaluate(set).points, 0)
}

export function check(
  d: Draft,
  view: RummikubView,
  openingPoints: number,
): CheckResult {
  const refuse = (
    code: CheckCode,
    reason: string,
    invalid: number[] = [],
  ): CheckResult => ({ ok: false, reason, invalid, code })

  if (d.placed.size === 0) {
    return refuse('nothing_placed', 'Play at least one tile from your rack.')
  }
  const invalid = d.sets.flatMap((set, i) =>
    evaluate(set).kind === 'invalid' ? [i] : [],
  )
  if (invalid.length > 0) {
    return refuse(
      'invalid_sets',
      'Every set on the table must be a valid group or run.',
      invalid,
    )
  }
  if (!view.players[view.you]?.opened) {
    if (
      d.sets.filter((set) => isOldSet(set, view)).length < view.table.length
    ) {
      return refuse(
        'table_changed',
        'You cannot change the sets on the table until you have made your first play.',
      )
    }
    const points = draftOpeningPoints(d, view)
    if (points < openingPoints) {
      return refuse(
        'opening_points',
        `Your first play is worth ${points} points; you need ${openingPoints}.`,
      )
    }
  }
  return { ok: true, sets: d.sets.map((set) => [...set]) }
}
