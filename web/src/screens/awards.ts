import type { Award } from '../protocol/types'

/** How an award is shown: skill awards are gold, funny ones purple, fallbacks plain. */
export type AwardTone = 'skill' | 'funny' | 'plain'

export interface AwardText {
  title: string
  /** The number behind the title, as a short phrase. */
  reason: string
  tone: AwardTone
  /** Decorative; the title carries the meaning. */
  glyph: string
}

const n = (count: number, one: string, many: string) =>
  `${count} ${count === 1 ? one : many}`

interface Def {
  title: (a: Award) => string
  reason: (v: number) => string
  tone: AwardTone
  glyph: string
}

const def = (
  title: string | ((a: Award) => string),
  reason: (v: number) => string,
  tone: AwardTone,
  glyph: string,
): Def => ({
  title: typeof title === 'string' ? () => title : title,
  reason,
  tone,
  glyph,
})

/** "a Skip-Bo", "an 8", "a 7": the card a stuck player sat on. */
function stuckCard(card: number | undefined): string {
  if (card === undefined) return 'a card'
  if (card === 0) return 'a Skip-Bo'
  return `${card === 8 || card === 11 ? 'an' : 'a'} ${card}`
}

const cardsPlayed = (v: number) => n(v, 'card played', 'cards played')

// The server picks the award and the number; the wording lives here (see
// docs/protocol.md, "result"). Ids the client does not know fall back below.
const DEFS: Record<string, Def> = {
  wild_child: def(
    'Wild Child',
    (v) => `${n(v, 'Skip-Bo wild', 'Skip-Bo wilds')} played`,
    'skill',
    '★',
  ),
  combo_king: def(
    'Combo King',
    (v) => `${n(v, 'card', 'cards')} in a single turn`,
    'skill',
    '♠',
  ),
  pile_closer: def(
    'Pile Closer',
    (v) => `${n(v, 'build pile', 'build piles')} completed`,
    'skill',
    '♦',
  ),
  fresh_hands: def(
    'Fresh Hands',
    (v) => `${n(v, 'empty hand', 'empty hands')} refilled`,
    'skill',
    '♥',
  ),
  architect: def(
    'Architect',
    (v) => `a run of ${v} on one discard pile`,
    'skill',
    '▲',
  ),
  stock_sprinter: def(
    'Stock Sprinter',
    (v) => `${n(v, 'stock card', 'stock cards')} played`,
    'skill',
    '»',
  ),
  clean_desk: def(
    'Clean Desk',
    (v) => `only ${n(v, 'card', 'cards')} discarded`,
    'skill',
    '◆',
  ),
  so_close: def(
    'So Close!',
    (v) => `${n(v, 'stock card', 'stock cards')} left`,
    'skill',
    '●',
  ),
  hoarder: def(
    'The Hoarder',
    (v) => `${n(v, 'card', 'cards')} left on discard piles`,
    'funny',
    '♣',
  ),
  leaning_tower: def(
    'Leaning Tower',
    (v) => `${n(v, 'card', 'cards')} on one discard pile`,
    'funny',
    '▮',
  ),
  cold_hands: def(
    'Cold Hands',
    (v) => `${n(v, 'turn', 'turns')} with nothing to play`,
    'funny',
    '▼',
  ),
  dragons_hoard: def(
    "Dragon's Hoard",
    (v) => `${n(v, 'Skip-Bo wild', 'Skip-Bo wilds')} still in hand`,
    'funny',
    '♛',
  ),
  discard_dumper: def(
    'Discard Dumper',
    (v) => `${n(v, 'card', 'cards')} discarded`,
    'funny',
    '↓',
  ),
  stuck: def(
    (a) => `Stuck on ${stuckCard(a.card)}`,
    (v) => `same stock card on top for ${n(v, 'turn', 'turns')}`,
    'funny',
    '≡',
  ),
  wild_on_a_one: def(
    'Wild on a One',
    (v) => `${n(v, 'wild', 'wilds')} spent on an empty pile`,
    'funny',
    '①',
  ),
  bottom_of_pile: def(
    'Bottom of the Pile',
    (v) => `${n(v, 'stock card', 'stock cards')} left`,
    'funny',
    '▬',
  ),
  stock_slacker: def(
    'Stock Slacker',
    (v) => `only ${n(v, 'stock card', 'stock cards')} played`,
    'funny',
    '○',
  ),
  nothing_to_see: def(
    'Nothing to See Here',
    (v) => `only ${n(v, 'card', 'cards')} played`,
    'funny',
    '∅',
  ),
  steady_hand: def('Steady Hand', cardsPlayed, 'plain', '•'),
  good_sport: def('Good Sport', cardsPlayed, 'plain', '•'),
  cool_customer: def('Cool Customer', cardsPlayed, 'plain', '•'),
  table_regular: def('Table Regular', cardsPlayed, 'plain', '•'),
}

/** Title, reason and look of an award; unknown ids get a neutral title. */
export function describeAward(a: Award): AwardText {
  // Own keys only: an id like "constructor" must not hit Object.prototype.
  const d = Object.prototype.hasOwnProperty.call(DEFS, a.id)
    ? DEFS[a.id]
    : undefined
  if (!d) return { title: 'Good game', reason: '', tone: 'plain', glyph: '•' }
  return {
    title: d.title(a),
    reason: d.reason(a.value),
    tone: d.tone,
    glyph: d.glyph,
  }
}
