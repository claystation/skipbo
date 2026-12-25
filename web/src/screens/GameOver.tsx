import type { CSSProperties } from 'react'
import type { GameView, RoomPlayer, RoomSettings } from '../protocol/types'
import { describeRules, rulesBadge } from '../games/skipbo/components/rules'
import { AwardBadge, StatsTable } from '../games/skipbo/screens/Recap'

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

const STAT_KEYS = [
  'cardsPlayed',
  'stockPlayed',
  'discarded',
  'wildsPlayed',
  'pilesCompleted',
  'mostInTurn',
] as const

/** Whether the view carries a result that can be laid out for every seat. */
function usableResult(view: GameView): boolean {
  const r = view.result
  const isObject = (x: unknown) => typeof x === 'object' && x !== null
  return (
    Array.isArray(r?.stats) &&
    Array.isArray(r?.awards) &&
    r.stats.length === view.players.length &&
    r.awards.length === view.players.length &&
    r.stats.every((st) =>
      STAT_KEYS.every((k) => typeof st?.[k] === 'number'),
    ) &&
    r.awards.every(
      (a) =>
        isObject(a) &&
        typeof a.id === 'string' &&
        typeof a.value === 'number' &&
        (a.card === undefined || typeof a.card === 'number'),
    )
  )
}

/**
 * Winner announcement, one award per player, the stats table and who is
 * ready for a rematch. Without a result (an older server) it falls back to the
 * plain list of final stock counts.
 */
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
  // The avatar and name every player row starts with.
  const seatLabel = (seat: number) => (
    <>
      <span className={`sb-avatar sb-seat-${seat}`} aria-hidden="true">
        {Array.from(name(seat))[0]}
      </span>
      <span className="sb-lobby__name">
        {name(seat)}
        {seat === view.you && ' (you)'}
      </span>
    </>
  )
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
  // A result that does not cover every seat cannot be laid out; show the plain list instead.
  const result = usableResult(view) ? view.result : null
  const seats = view.players.map((_, seat) => seat)
  const names = seats.map(name)
  return (
    <main className="sb-screen">
      <section
        className={`sb-panel sb-lobby${result ? ' sb-gameover' : ''}`}
        aria-label="Game over"
      >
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
        {rules && rulesBadge(rules) && (
          <p className="sb-help">
            Rules: {describeRules(rules)}. A rematch keeps them.
          </p>
        )}
        {result ? (
          <>
            <h2 className="sb-label">Awards</h2>
            <ol className="sb-awards">
              {standings.map(({ seat, left }, i) => (
                <li
                  key={seat}
                  className={`sb-award${seat === winner ? ' is-winner' : ''}`}
                  style={{ '--i': i } as CSSProperties}
                >
                  <div className="sb-award__who">
                    {seatLabel(seat)}
                    {seat === winner && (
                      <span className="sb-award__tag">Winner</span>
                    )}
                    <span className="sb-lobby__status">{statusOf(seat)}</span>
                  </div>
                  {result.awards[seat] && (
                    <AwardBadge award={result.awards[seat]} />
                  )}
                  <div className="sb-award__foot">
                    <span>Cards left in stock</span>
                    <b>{left}</b>
                  </div>
                </li>
              ))}
            </ol>
            <h2 className="sb-label">The numbers</h2>
            <StatsTable stats={result.stats} names={names} seats={seats} />
          </>
        ) : (
          <>
            <h2 className="sb-label">Cards left in stock</h2>
            <ol className="sb-lobby__players">
              {standings.map(({ seat, left }) => (
                <li key={seat} className="sb-lobby__player">
                  {seatLabel(seat)}
                  <span className="sb-lobby__status">{statusOf(seat)}</span>
                  <b>{left}</b>
                </li>
              ))}
            </ol>
          </>
        )}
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
