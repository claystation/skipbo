import type { TileId } from '../../protocol/types'
import { colourOf, isJoker, TILE_COUNT, valueOf } from './tiles'

// The same rules as internal/games/rummikub/set.go; set-cases.json holds both to them.

export interface SetInfo {
  kind: 'group' | 'run' | 'invalid'
  points: number
}

const MIN_SET = 3
const MAX_GROUP = 4
const MAX_RUN = 13
const MAX_VALUE = 13

/** Whether every id is valid and occurs once. */
function distinct(tiles: readonly TileId[]): boolean {
  const valid = tiles.every(
    (t) => Number.isInteger(t) && t >= 0 && t < TILE_COUNT,
  )
  return valid && new Set(tiles).size === tiles.length
}

/** Value times size if tiles are a group, else 0. */
function groupPoints(tiles: readonly TileId[]): number {
  if (tiles.length > MAX_GROUP) return 0
  const numbered = tiles.filter((t) => !isJoker(t))
  if (numbered.length === 0) return 0
  const value = valueOf(numbered[0])!
  if (numbered.some((t) => valueOf(t) !== value)) return 0
  if (new Set(numbered.map(colourOf)).size !== numbered.length) return 0
  return value * tiles.length
}

/** Sum of the run if tiles are a run listed low to high, else 0. */
function runPoints(tiles: readonly TileId[]): number {
  const first = tiles.findIndex((t) => !isJoker(t))
  if (first < 0) return 0
  const colour = colourOf(tiles[first])
  const start = valueOf(tiles[first])! - first
  const end = start + tiles.length - 1
  if (start < 1 || end > MAX_VALUE) return 0
  const fits = tiles.every(
    (t, i) =>
      isJoker(t) || (colourOf(t) === colour && valueOf(t) === start + i),
  )
  return fits ? ((start + end) * tiles.length) / 2 : 0
}

export function evaluate(tiles: readonly TileId[]): SetInfo {
  const invalid: SetInfo = { kind: 'invalid', points: 0 }
  if (tiles.length < MIN_SET || tiles.length > MAX_RUN || !distinct(tiles)) {
    return invalid
  }
  const group = groupPoints(tiles)
  const run = runPoints(tiles)
  if (group > 0 && group >= run) return { kind: 'group', points: group }
  if (run > 0) return { kind: 'run', points: run }
  return invalid
}

/**
 * The same tiles in a valid order if there is one, otherwise as they were. A
 * set that is already valid keeps its order, so jokers keep their place.
 */
export function arrange(tiles: readonly TileId[]): TileId[] {
  const unchanged = [...tiles]
  if (evaluate(tiles).kind !== 'invalid') return unchanged
  if (tiles.length < MIN_SET || tiles.length > MAX_RUN || !distinct(tiles)) {
    return unchanged
  }

  // A group is valid in any order, so only a run is left to try.
  const jokers = tiles.filter(isJoker)
  const numbered = tiles
    .filter((t) => !isJoker(t))
    .sort((a, b) => valueOf(a)! - valueOf(b)!)
  if (numbered.length === 0) return unchanged

  const low = valueOf(numbered[0])!
  const high = valueOf(numbered[numbered.length - 1])!
  const run: TileId[] = []
  for (let value = low, i = 0; value <= high; value++) {
    if (i < numbered.length && valueOf(numbered[i]) === value) {
      run.push(numbered[i++])
    } else if (jokers.length > 0) {
      run.push(jokers.shift()!)
    } else {
      return unchanged
    }
  }
  const atEnd = jokers.splice(0, MAX_VALUE - high)
  const result = [...jokers, ...run, ...atEnd]
  // Rejects duplicate values, mixed colours and jokers that do not fit.
  return result.length === tiles.length && evaluate(result).kind === 'run'
    ? result
    : unchanged
}
