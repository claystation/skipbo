import type { GameView, RoomPlayer, RoomSettings } from '../protocol/types'
import { describeStock } from '../components/rules'

export interface GameOverProps {
  view: GameView
  players: Pick<RoomPlayer, 'name' | 'connected' | 'away' | 'ready'>[]
  /** Seat of the host, who can start the rematch without waiting for everyone. */
  host: number
  /** The room's rules, which the rematch keeps. */
  rules?: RoomSettings
  onRematch: () => void
  /** Host only: start the rematch with the players who are ready now. */
  onStartNow: () => void
  onLeave: () => void
}

/** Winner announcement, final stock counts and who is ready for a rematch. */
export function GameOver({
  view,
  players,
  host,
  rules,
  onRematch,
  onStartNow,
  onLeave,
}: GameOverProps) {
  const name = (seat: number) => players[seat]?.name ?? `Player ${seat + 1}`
  const winner = view.winner
  const youWon = winner === view.you
  // Fewest stock cards left first: that is how close each player came.
  const standings = view.players
    .map((p, seat) => ({ seat, left: p.stockCount }))
    .sort((a, b) => a.left - b.left || a.seat - b.seat)
  // Players who dropped a moment ago still hold their seat and are waited for.
  const present = players.filter((p) => !p.away)
  const readyCount = present.filter((p) => p.ready).length
  const iAmReady = players[view.you]?.ready ?? false
  // With everyone ready the server starts by itself; this is for the host
  // who does not want to wait for the rest.
  const canStartNow =
    view.you === host && readyCount >= 2 && readyCount < present.length
  const statusOf = (seat: number) => {
    const p = players[seat]
    if (p?.away) return 'Away'
    if (p?.ready) return 'Ready'
    return p?.connected ? 'Waiting' : 'Reconnecting…'
  }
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
        {rules && rules.stock !== 'classic' && (
          <p className="sb-help">
            Rules: {describeStock(rules.stock)}. A rematch keeps them.
          </p>
        )}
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
              <span className="sb-lobby__status">{statusOf(seat)}</span>
              <b>{left}</b>
            </li>
          ))}
        </ol>
        <p className="sb-help" role="status">
          {readyCount} of {present.length} ready for another game
        </p>
        <button
          type="button"
          className="sb-btn sb-btn--primary sb-btn--block"
          onClick={onRematch}
          disabled={iAmReady}
        >
          {iAmReady ? 'Waiting for the others…' : 'Play again'}
        </button>
        {canStartNow && (
          <button
            type="button"
            className="sb-btn sb-btn--block"
            onClick={onStartNow}
          >
            Start without waiting
          </button>
        )}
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
