import type { RummikubView } from '../../protocol/types'
import type { GameModule } from '../types'
import { describeAward } from './awards'

/** What the shared game-over screen says about a finished Rummikub game. */
export const recap: GameModule<RummikubView>['recap'] = {
  winnerLine: (v, winner, youWon) => {
    const who = youWon ? 'You' : winner
    return v.result?.reason === 'blocked'
      ? `Nobody could play. ${who} had the fewest points left.`
      : `${who} emptied the rack first.`
  },
  // Highest score first. The winner leads a tie (a blocked game can score 0 for all).
  standings: (v) =>
    v.players
      .map((_, seat) => ({ seat, value: v.result?.stats?.[seat]?.score ?? 0 }))
      .sort(
        (a, b) =>
          b.value - a.value ||
          Number(b.seat === v.winner) - Number(a.seat === v.winner) ||
          a.seat - b.seat,
      ),
  standingLabel: 'Score',
  rows: [
    { label: 'Score', get: (s) => s.score, markMost: true },
    { label: 'Tiles played', get: (s) => s.tilesPlayed, markMost: true },
    { label: 'Sets laid', get: (s) => s.setsLaid, markMost: true },
    { label: 'Tiles rearranged', get: (s) => s.tilesMoved, markMost: true },
    { label: 'Jokers played', get: (s) => s.jokersPlayed, markMost: true },
    // Not marked: more is not better here.
    { label: 'Tiles drawn', get: (s) => s.tilesDrawn },
    {
      label: 'Most tiles in one turn',
      get: (s) => s.mostInTurn,
      markMost: true,
    },
    { label: 'Tiles left', get: (s) => s.tilesLeft },
  ],
  describeAward,
}
