import type { Award } from '../../protocol/types'
import type { AwardText, AwardTone } from '../types'

const n = (count: number, one: string, many: string) =>
  `${count} ${count === 1 ? one : many}`

const tiles = (v: number) => n(v, 'tile', 'tiles')
const points = (v: number) => n(v, 'point', 'points')
const jokers = (v: number) => n(v, 'joker', 'jokers')
const tilesPlayed = (v: number) => `${tiles(v)} played`

interface Def {
  title: string
  reason: (v: number) => string
  tone: AwardTone
  glyph: string
}

const def = (
  title: string,
  reason: (v: number) => string,
  tone: AwardTone,
  glyph: string,
): Def => ({ title, reason, tone, glyph })

// The server picks the award and the number; the wording lives here (see
// docs/protocol.md, "result"). Ids the client does not know fall back below.
const DEFS: Record<string, Def> = {
  table_turner: def(
    'Table Turner',
    (v) => `${tiles(v)} rearranged`,
    'skill',
    '↻',
  ),
  big_drop: def('Big Drop', (v) => `${tiles(v)} in one turn`, 'skill', '♠'),
  grand_opening: def(
    'Grand Opening',
    (v) => `opened with ${points(v)}`,
    'skill',
    '♦',
  ),
  joker_juggler: def(
    'Joker Juggler',
    (v) => `${jokers(v)} played`,
    'skill',
    '★',
  ),
  long_train: def(
    'Head of the Polonaise',
    (v) => `a run of ${tiles(v)}`,
    'skill',
    '»',
  ),
  set_dresser: def(
    'Set Dresser',
    (v) => `${n(v, 'set', 'sets')} laid`,
    'skill',
    '▲',
  ),
  on_a_roll: def(
    'On a Roll',
    (v) => `played ${n(v, 'turn', 'turns')} in a row`,
    'skill',
    '♥',
  ),
  early_bird: def('Early Bird', (v) => `opened in turn ${v}`, 'skill', '◆'),
  almost_there: def(
    'Almost There',
    (v) => `only ${tiles(v)} left`,
    'funny',
    '●',
  ),
  tile_magnet: def('Tile Magnet', (v) => `${tiles(v)} drawn`, 'funny', '↓'),
  joker_hostage: def(
    'Hostage Taker',
    (v) => `${jokers(v)} left on the rack`,
    'funny',
    '♛',
  ),
  heavy_luggage: def(
    'Heavy Luggage',
    (v) => `${points(v)} left on the rack`,
    'funny',
    '▮',
  ),
  late_bloomer: def(
    'Late Bloomer',
    (v) => `opened only in turn ${v}`,
    'funny',
    '♣',
  ),
  never_joined: def(
    'Missed the Party',
    (v) => `never opened, ${tiles(v)} left`,
    'funny',
    '○',
  ),
  wallflower: def('Wallflower', (v) => `only ${tiles(v)} played`, 'funny', '∅'),
  steady_hand: def('Steady Hand', tilesPlayed, 'plain', '•'),
  good_sport: def('Good Sport', tilesPlayed, 'plain', '•'),
  cool_customer: def('Cool Customer', tilesPlayed, 'plain', '•'),
  table_regular: def('Table Regular', tilesPlayed, 'plain', '•'),
}

/** Title, reason and look of an award; unknown ids get a neutral title. */
export function describeAward(a: Award): AwardText {
  // Own keys only: an id like "constructor" must not hit Object.prototype.
  const d = Object.hasOwn(DEFS, a.id) ? DEFS[a.id] : undefined
  if (!d) return { title: 'Good game', reason: '', tone: 'plain', glyph: '•' }
  return {
    title: d.title,
    reason: d.reason(a.value),
    tone: d.tone,
    glyph: d.glyph,
  }
}
