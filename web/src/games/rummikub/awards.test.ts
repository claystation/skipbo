import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describeAward } from './awards'

// Vitest runs in web/.
const protocol = readFileSync(
  resolve(process.cwd(), '../docs/protocol.md'),
  'utf8',
)

// The Rummikub sentence that lists every id.
const listed = protocol.match(/The (\d+) ids are (.*?)Unknown ids/)!
const ids = [...listed[2].matchAll(/`([a-z_]+)`/g)].map((m) => m[1])

describe('describeAward', () => {
  it('has a text for every id in docs/protocol.md', () => {
    expect(ids).toHaveLength(Number(listed[1]))
    for (const id of ids) {
      const a = describeAward({ id, value: 2 })
      expect(a.title, id).not.toBe('Good game')
      expect(a.reason, id).toContain('2')
    }
  })

  it.each([
    ['table_turner', '1 tile rearranged', '5 tiles rearranged', 'skill'],
    ['big_drop', '1 tile in one turn', '5 tiles in one turn', 'skill'],
    ['grand_opening', 'opened with 1 point', 'opened with 5 points', 'skill'],
    ['joker_juggler', '1 joker played', '5 jokers played', 'skill'],
    ['long_train', 'a run of 1 tile', 'a run of 5 tiles', 'skill'],
    ['set_dresser', '1 set laid', '5 sets laid', 'skill'],
    ['on_a_roll', 'played 1 turn in a row', 'played 5 turns in a row', 'skill'],
    ['early_bird', 'opened in turn 1', 'opened in turn 5', 'skill'],
    ['almost_there', 'only 1 tile left', 'only 5 tiles left', 'funny'],
    ['tile_magnet', '1 tile drawn', '5 tiles drawn', 'funny'],
    [
      'joker_hostage',
      '1 joker left on the rack',
      '5 jokers left on the rack',
      'funny',
    ],
    [
      'heavy_luggage',
      '1 point left on the rack',
      '5 points left on the rack',
      'funny',
    ],
    ['late_bloomer', 'opened only in turn 1', 'opened only in turn 5', 'funny'],
    [
      'never_joined',
      'never opened, 1 tile left',
      'never opened, 5 tiles left',
      'funny',
    ],
    ['wallflower', 'only 1 tile played', 'only 5 tiles played', 'funny'],
    ['steady_hand', '1 tile played', '5 tiles played', 'plain'],
  ])('words %s', (id, one, many, tone) => {
    expect(describeAward({ id, value: 1 })).toMatchObject({ reason: one, tone })
    expect(describeAward({ id, value: 5 }).reason).toBe(many)
  })

  it('shows a neutral title for unknown ids and inherited keys', () => {
    for (const id of ['from_the_future', 'constructor', '__proto__'])
      expect(describeAward({ id, value: 1 }).title).toBe('Good game')
  })
})
