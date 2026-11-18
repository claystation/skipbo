import type { GameView, RoomPlayer } from '../protocol/types'

export interface GameOverProps {
  view: GameView
  players: Pick<RoomPlayer, 'name'>[]
  onRematch: () => void
  onLeave: () => void
}

/** Winner announcement, final stock counts and the way back to the lobby. */
export function GameOver({ view, players, onRematch, onLeave }: GameOverProps) {
  const name = (seat: number) => players[seat]?.name ?? `Player ${seat + 1}`
  const winner = view.winner
  const youWon = winner === view.you
  // Fewest stock cards left first: that is how close each player came.
  const standings = view.players
    .map((p, seat) => ({ seat, left: p.stockCount }))
    .sort((a, b) => a.left - b.left || a.seat - b.seat)
  return (
    <main className="sb-screen">
      <section className="sb-panel sb-lobby" aria-label="Game over">
        <div role="status">
          <h1 className="sb-wordmark sb-landing__title">
            {winner === null
              ? 'Game over'
              : youWon
                ? 'You win!'
                : `${name(winner)} wins!`}
          </h1>
        </div>
        <p className="sb-help">
          {winner === null
            ? 'The game ended.'
            : `${youWon ? 'You emptied' : `${name(winner)} emptied`} the stock pile first.`}
        </p>
        <h2 className="sb-label">Cards left in stock</h2>
        <ol className="sb-lobby__players">
          {standings.map(({ seat, left }) => (
            <li key={seat} className="sb-lobby__player">
              <span className={`sb-avatar sb-seat-${seat}`} aria-hidden="true">
                {Array.from(name(seat))[0]}
              </span>
              <span className="sb-lobby__name">
                {name(seat)}
                {seat === view.you && ' (you)'}
              </span>
              <b>{left}</b>
            </li>
          ))}
        </ol>
        <button
          type="button"
          className="sb-btn sb-btn--primary sb-btn--block"
          onClick={onRematch}
        >
          Play again
        </button>
        <button
          type="button"
          className="sb-btn sb-btn--ghost sb-btn--block"
          onClick={onLeave}
        >
          Leave room
        </button>
      </section>
    </main>
  )
}
