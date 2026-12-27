import cases from './set-cases.json'
import { arrange, evaluate } from './sets'

// Red n is 38 + n; 104 and 105 are jokers.
const red = (...values: number[]) => values.map((v) => 38 + v)
const J = 104
const K = 105

describe('evaluate', () => {
  it.each(cases)('$name', ({ tiles, kind, points }) => {
    expect(evaluate(tiles)).toEqual({ kind, points })
  })
})

describe('arrange', () => {
  it.each([
    ['a shuffled run', red(5, 3, 4), red(3, 4, 5)],
    ['a joker in a gap', [J, ...red(6, 4)], [...red(4), J, ...red(6)]],
    ['a joker at the end', [J, ...red(4, 3)], [...red(3, 4), J]],
    ['a run up to 13, joker low', [J, ...red(13, 12)], [J, ...red(12, 13)]],
    ['two jokers', [J, ...red(9), K, ...red(7)], [...red(7), J, ...red(9), K]],
    [
      'two jokers, one high one low',
      [J, K, ...red(12, 11)],
      [K, ...red(11, 12), J],
    ],
  ])('orders %s', (_, input, expected) => {
    expect(arrange(input)).toEqual(expected)
  })

  it.each([
    ['a group', [43, 4, 17]],
    ['a valid run with a joker at the front', [J, ...red(4, 5)]],
    ['hopeless input', red(3, 9, 4)],
    ['mixed colours', [41, 3, 43]],
    ['a repeated value', [41, 93, 42]],
    ['too few tiles', red(4, 3)],
    ['only jokers and nothing', []],
  ])('leaves %s as it is', (_, input) => {
    const before = [...input]
    const result = arrange(input)
    expect(result).toEqual(before)
    expect(result).not.toBe(input)
    expect(input).toEqual(before)
  })

  it('finds a valid order for every rotation of a run', () => {
    const run = [...red(2, 3), J, ...red(5, 6), K]
    for (let i = 0; i < run.length; i++) {
      const input = [...run.slice(i), ...run.slice(0, i)].reverse()
      const result = arrange(input)
      expect(evaluate(result).kind).toBe('run')
      expect([...result].sort()).toEqual([...run].sort())
    }
  })
})
