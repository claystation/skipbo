import type { AwardText, RecapRow } from '../games/types'

/** A player's award: a medal, the title and the number behind it. */
export function AwardBadge({ award }: { award: AwardText }) {
  const { title, reason, tone, glyph } = award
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
export function StatsTable<S>({
  rows,
  stats,
  names,
  seats,
}: {
  rows: RecapRow<S>[]
  stats: S[]
  names: string[]
  seats: number[]
}) {
  return (
    <div
      className="sb-stats"
      role="region"
      aria-label="Game statistics"
      tabIndex={0}
    >
      <table>
        <thead>
          <tr>
            <th scope="col">
              <span className="sb-vh">Statistic</span>
            </th>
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
          {rows.map((row) => {
            const values = seats.map((seat) => row.get(stats[seat]))
            const top = Math.max(...values)
            const allEqual = values.every((x) => x === values[0])
            return (
              <tr key={row.label}>
                <th scope="row">{row.label}</th>
                {values.map((v, i) => {
                  const best = row.markMost && !allEqual && v === top
                  return (
                    <td key={seats[i]} className={best ? 'is-best' : undefined}>
                      {v}
                      {best && <span className="sb-vh"> (most)</span>}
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
