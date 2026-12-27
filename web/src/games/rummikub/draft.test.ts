import type { RummikubView, TileId } from '../../protocol/types'
import {
  check,
  draftOpeningPoints,
  moveTiles,
  startDraft,
  type Draft,
  type Target,
} from './draft'

const black = (...values: number[]) => values.map((v) => v - 1)
const red = (...values: number[]) => values.map((v) => 38 + v)
const black5b = 56 // the second black 5
const J = 104

function view(table: TileId[][], rack: TileId[], opened = true): RummikubView {
  return {
    game: 'rummikub',
    you: 0,
    players: [
      { rackCount: rack.length, rack, opened },
      { rackCount: 14, rack: null, opened: false },
    ],
    table,
    pool: 40,
    current: 0,
    winner: null,
    result: null,
  }
}

const toSet = (index: number): Target => ({ kind: 'set', index })
const NEW: Target = { kind: 'new' }
const RACK: Target = { kind: 'rack' }

describe('startDraft', () => {
  it('copies the table and own rack', () => {
    const v = view([red(3, 4, 5)], black(1))
    const d = startDraft(v)
    expect(d).toEqual({ sets: v.table, rack: black(1), placed: new Set() })
    expect(d.sets[0]).not.toBe(v.table[0])
  })

  it('gives a spectator an empty rack', () => {
    expect(startDraft({ ...view([], []), you: -1 }).rack).toEqual([])
  })
})

describe('moveTiles', () => {
  it('moves rack tiles to a new set, arranged, and marks them placed', () => {
    const d = startDraft(view([], [...red(5, 3, 4), 0]))
    const next = moveTiles(d, red(5, 3, 4), NEW)
    expect(next.sets).toEqual([red(3, 4, 5)])
    expect(next.rack).toEqual([0])
    expect(next.placed).toEqual(new Set(red(3, 4, 5)))
    expect(d.rack).toHaveLength(4)
    expect(d.sets).toEqual([])
    expect(d.placed.size).toBe(0)
  })

  it('arranges the target set and drops empty sets', () => {
    const d = startDraft(view([red(6), red(3, 4)], []))
    const next = moveTiles(d, red(6), toSet(1))
    expect(next.sets).toEqual([red(3, 4, 6)])
    expect(next.placed.size).toBe(0)
  })

  it('numbers the target as before the move', () => {
    const d = startDraft(view([red(5), black(1, 2), red(3, 4)], black(9)))
    const next = moveTiles(d, red(5), toSet(2))
    expect(next.sets).toEqual([black(1, 2), red(3, 4, 5)])
  })

  it('keeps everything when tiles land on their own set', () => {
    const d = startDraft(view([red(3, 4, 5, 6, 7)], black(9)))
    expect(moveTiles(d, red(5), toSet(0))).toBe(d)
    const mixed = moveTiles(d, [...red(5), ...black(9)], toSet(0))
    expect(mixed.sets).toEqual([[...red(3, 4, 5, 6, 7), ...black(9)]])
  })

  it('ignores unknown tiles and targets', () => {
    const d = startDraft(view([red(3, 4, 5)], black(9)))
    expect(moveTiles(d, [70], NEW)).toBe(d)
    expect(moveTiles(d, black(9), toSet(3))).toBe(d)
  })

  it('never sends an old table tile to the rack', () => {
    const d = startDraft(view([red(3, 4, 5)], []))
    expect(moveTiles(d, red(4), RACK)).toBe(d)
  })

  it('sends back only the placed tiles of a mixed selection', () => {
    let d = startDraft(view([red(3, 4, 5)], red(6)))
    d = moveTiles(d, red(6), toSet(0))
    const next = moveTiles(d, red(5, 6), RACK)
    expect(next.sets).toEqual([red(3, 4, 5)])
    expect(next.rack).toEqual(red(6))
    expect(next.placed.size).toBe(0)
  })

  it('splits a run when a tile it already holds is inserted', () => {
    const d = startDraft(view([black(3, 4, 5, 6, 7), red(1, 2, 3)], [black5b]))
    const next = moveTiles(d, [black5b], toSet(0))
    expect(next.sets).toEqual([
      black(3, 4, 5),
      [black5b, ...black(6, 7)],
      red(1, 2, 3),
    ])
  })

  it('does not split when a half would be too short', () => {
    const d = startDraft(view([black(4, 5, 6)], [black5b]))
    expect(moveTiles(d, [black5b], toSet(0)).sets).toEqual([
      [...black(4, 5, 6), black5b],
    ])
  })

  it('splits a run when a tile leaves its middle, valid or not', () => {
    const d = startDraft(view([red(3, 4, 5, 6, 7), black(1, 2, 3)], []))
    const next = moveTiles(d, red(5), NEW)
    expect(next.sets).toEqual([red(3, 4), red(6, 7), black(1, 2, 3), red(5)])
    expect(d.sets[0]).toEqual(red(3, 4, 5, 6, 7))
  })

  it('does not split a group', () => {
    const d = startDraft(view([[4, 17, 30, 43]], []))
    expect(moveTiles(d, [17], NEW).sets).toEqual([[4, 30, 43], [17]])
  })
})

describe('check', () => {
  const failure = (d: Draft, v: RummikubView) => {
    const result = check(d, v, 30)
    if (result.ok) throw new Error('expected a refusal')
    return result
  }

  it('wants a tile from the rack first', () => {
    const v = view([red(3, 4)], black(1), false)
    expect(failure(startDraft(v), v).code).toBe('nothing_placed')
  })

  it('names the invalid sets before anything else about the table', () => {
    const v = view([red(3, 4, 5)], black(1), false)
    const d = moveTiles(startDraft(v), black(1), toSet(0))
    expect(failure(d, v)).toMatchObject({
      code: 'invalid_sets',
      invalid: [0],
    })
  })

  it('refuses a changed table before opening', () => {
    const v = view([red(3, 4, 5)], red(6), false)
    const d = moveTiles(startDraft(v), red(6), toSet(0))
    expect(failure(d, v).code).toBe('table_changed')
    const opened = view([red(3, 4, 5)], red(6))
    expect(check(d, opened, 30)).toEqual({ ok: true, sets: [red(3, 4, 5, 6)] })
  })

  it('counts the opening points of new sets only', () => {
    const v = view([red(11, 12, 13)], black(7, 8, 9), false)
    const d = moveTiles(startDraft(v), black(7, 8, 9), NEW)
    expect(draftOpeningPoints(d, v)).toBe(24)
    expect(failure(d, v)).toEqual({
      ok: false,
      code: 'opening_points',
      reason: 'Your first play is worth 24 points; you need 30.',
      invalid: [],
    })
  })

  it('counts a joker as the tile it stands for', () => {
    const v = view([], [...black(9, 10), J], false)
    const d = moveTiles(startDraft(v), [...black(9, 10), J], NEW)
    expect(draftOpeningPoints(d, v)).toBe(30)
    expect(check(d, v, 30).ok).toBe(true)
  })
})

// mulberry32: a small seeded generator, so a failure is repeatable.
function random(seed: number) {
  let a = seed
  return (n: number) => {
    a = (a + 0x6d2b79f5) | 0
    let t = Math.imul(a ^ (a >>> 15), 1 | a)
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t
    return Math.floor((((t ^ (t >>> 14)) >>> 0) / 2 ** 32) * n)
  }
}

describe('random moves', () => {
  const table = [
    black(3, 4, 5, 6, 7),
    [4 + 13, 4 + 26, 4 + 39],
    red(9, 10, 11, 12),
  ]
  const rack = [black5b, ...black(8, 2), ...red(8, 13, 2), J, 105, 62, 75]
  const all = [...table.flat(), ...rack].sort((a, b) => a - b)
  const old = new Set(table.flat())

  it('never loses, doubles or takes back table tiles', () => {
    for (let seed = 0; seed < 500; seed++) {
      const next = random(seed)
      let d = startDraft(view(table, rack))
      for (let step = 0; step < 40; step++) {
        const where = next(d.sets.length + 3)
        const to: Target =
          where < d.sets.length
            ? toSet(where)
            : where === d.sets.length
              ? NEW
              : RACK
        const tiles = Array.from(
          { length: 1 + next(next(4) === 0 ? 5 : 1) },
          () => all[next(all.length)],
        )
        const before = JSON.stringify([d.sets, d.rack, [...d.placed]])
        const moved = moveTiles(d, tiles, to)
        expect(JSON.stringify([d.sets, d.rack, [...d.placed]])).toBe(before)
        d = moved

        const onTable = d.sets.flat()
        const at = `seed ${seed}, step ${step}`
        expect(
          [...onTable, ...d.rack].sort((a, b) => a - b),
          at,
        ).toEqual(all)
        expect(
          d.rack.filter((t) => old.has(t)),
          at,
        ).toEqual([])
        expect(
          d.sets.every((set) => set.length > 0),
          at,
        ).toBe(true)
        expect(new Set(onTable.filter((t) => !old.has(t))), at).toEqual(
          d.placed,
        )
      }
    }
  }, 30_000)
})
