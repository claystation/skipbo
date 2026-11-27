import { describeAward } from './awards'

describe('describeAward', () => {
  it('words a skill award with its number', () => {
    expect(describeAward({ id: 'wild_child', value: 7 })).toMatchObject({
      title: 'Wild Child',
      reason: '7 Skip-Bo wilds played',
      tone: 'skill',
    })
  })

  it('uses the singular for one', () => {
    expect(describeAward({ id: 'hoarder', value: 1 }).reason).toBe(
      '1 card left on discard piles',
    )
  })

  it('names the stuck card in the title', () => {
    expect(describeAward({ id: 'stuck', value: 4, card: 7 })).toMatchObject({
      title: 'Stuck on a 7',
      reason: 'same stock card on top for 4 turns',
      tone: 'funny',
    })
  })

  it('uses "an" before 8 and 11', () => {
    for (const [card, title] of [
      [8, 'Stuck on an 8'],
      [11, 'Stuck on an 11'],
      [12, 'Stuck on a 12'],
    ] as const)
      expect(describeAward({ id: 'stuck', value: 3, card }).title).toBe(title)
  })

  it('names a stuck Skip-Bo card', () => {
    expect(describeAward({ id: 'stuck', value: 3, card: 0 }).title).toBe(
      'Stuck on a Skip-Bo',
    )
  })

  it('does not mistake inherited object keys for awards', () => {
    for (const id of ['constructor', 'toString', '__proto__'])
      expect(describeAward({ id, value: 1 }).title).toBe('Good game')
  })

  it('shows a neutral title for an award id it does not know', () => {
    expect(describeAward({ id: 'from_the_future', value: 3 })).toMatchObject({
      title: 'Good game',
      tone: 'plain',
    })
  })
})
