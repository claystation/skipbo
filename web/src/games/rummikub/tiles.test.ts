import { colourOf, isJoker, tileName, valueOf } from './tiles'

describe('tiles', () => {
  it('decodes colour and value, both copies', () => {
    expect([0, 13, 26, 39].map(colourOf)).toEqual([
      'black',
      'blue',
      'orange',
      'red',
    ])
    expect([0, 12, 51, 52, 103].map(valueOf)).toEqual([1, 13, 13, 1, 13])
    expect(colourOf(103)).toBe('red')
  })

  it('knows the jokers', () => {
    expect([103, 104, 105, 106].map(isJoker)).toEqual([
      false,
      true,
      true,
      false,
    ])
    expect(colourOf(104)).toBeNull()
    expect(valueOf(105)).toBeNull()
  })

  it('names tiles', () => {
    expect(tileName(45)).toBe('red 7')
    expect(tileName(104)).toBe('joker')
  })
})
