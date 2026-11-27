import type { GameResult, PlayerStats } from '../protocol/types'
import { describeAward } from './awards'

interface Row {
  label: string
  get: (s: PlayerStats) => number
}

const ROWS: Row[] = [
  { label: 'Cards played', get: (s) => s.cardsPlayed },
  { label: 'From stock pile', get: (s) => s.stockPlayed },
  { label: 'Cards discarded', get: (s) => s.discarded },
  { label: 'Skip-Bo wilds played', get: (s) => s.wildsPlayed },
  { label: 'Build piles completed', get: (s) => s.pilesCompleted },
  { label: 'Most cards in one turn', get: (s) => s.mostInTurn },
]

/** A player's award: a medal, the title and the number behind it. */
export function AwardBadge({ award }: { award: GameResult['awards'][number] }) {
  const { title, reason, tone, glyph } = describeAward(award)
  return (
    <div className="sb-award__prize">
      <span
        className={`sb-medal sb-medal--${tone}`}
        aria-hidden="true"
        data-testid="award-medal"
      >
        {glyph}
      </span>
      <div className="sb-award__text">
        <div className="sb-award__title" data-testid="award-title">
          {title}
        </div>
        {reason && <div className="sb-award__reason">{reason}</div>}
      </div>
    </div>
  )
}

/** One column per player, in seat order; the best value in each row is marked. */
export function StatsTable({
  stats,
  names,
  seats,
}: {
  stats: PlayerStats[]
  names: string[]
  seats: number[]
}) {
  return (
    <div className="sb-stats">
      <table>
        <caption className="sb-sr-only">Game statistics</caption>
        <thead>
          <tr>
            <td />
            {seats.map((seat) => (
              <th key={seat} scope="col">
                <span className="sb-stats__who">
                  <span
                    className={`sb-avatar sb-stats__avatar sb-seat-${seat}`}
                    aria-hidden="true"
                  >
                    {Array.from(names[seat])[0]}
                  </span>
                  {names[seat]}
                </span>
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {ROWS.map((row) => {
            const values = seats.map((seat) => row.get(stats[seat]))
            const top = Math.max(...values)
            return (
              <tr key={row.label}>
                <th scope="row">{row.label}</th>
                {values.map((v, i) => {
                  const best = top > 0 && v === top
                  return (
                    <td key={seats[i]} className={best ? 'is-best' : undefined}>
                      {v}
                      {best && <span className="sb-sr-only"> (most)</span>}
                    </td>
                  )
                })}
              </tr>
            )
          })}
        </tbody>
      </table>
    </div>
  )
}
