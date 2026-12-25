import type { SkipboView } from '../../../protocol/types'
import type { GameModule } from '../../types'
import { describeAward } from './awards'

/** What the shared game-over screen says about a finished Skip-Bo game. */
export const recap: GameModule<SkipboView>['recap'] = {
  winnerLine: (_, winner, youWon) =>
    `${youWon ? 'You' : winner} emptied the stock pile first.`,
  // Fewest stock cards left first: that is how close each player came.
  standings: (v) =>
    v.players
      .map((p, seat) => ({ seat, value: p.stockCount }))
      .sort((a, b) => a.value - b.value || a.seat - b.seat),
  standingLabel: 'Cards left in stock',
  rows: [
    { label: 'Cards played', get: (s) => s.cardsPlayed, markMost: true },
    { label: 'From stock pile', get: (s) => s.stockPlayed, markMost: true },
    // Not marked: more discards are not better, and not worse either.
    { label: 'Cards discarded', get: (s) => s.discarded },
    {
      label: 'Skip-Bo wilds played',
      get: (s) => s.wildsPlayed,
      markMost: true,
    },
    {
      label: 'Build piles completed',
      get: (s) => s.pilesCompleted,
      markMost: true,
    },
    {
      label: 'Most cards in one turn',
      get: (s) => s.mostInTurn,
      markMost: true,
    },
  ],
  describeAward,
}
