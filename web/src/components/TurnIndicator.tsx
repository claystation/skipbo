export interface TurnIndicatorProps {
  mine: boolean
  name: string
  /** The server is playing this player's turns. */
  away?: boolean
}

export function TurnIndicator({ mine, name, away }: TurnIndicatorProps) {
  const sub = mine
    ? 'Play cards, then discard one to end your turn'
    : away
      ? 'Away · the server is playing this turn'
      : 'Waiting for them to play'
  return (
    <div
      className={`sb-turn sb-turn--${mine ? 'mine' : 'theirs'}`}
      role="status"
      aria-live="polite"
    >
      <span className="sb-turn__dot" aria-hidden="true" />
      <span className="sb-turn__text">
        <strong>{mine ? 'Your turn' : `${name}’s turn`}</strong>
        <span className="sb-turn__sub">{sub}</span>
      </span>
    </div>
  )
}
