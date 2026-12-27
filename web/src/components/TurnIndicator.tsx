export interface TurnIndicatorProps {
  mine: boolean
  name: string
  /** The server is playing this player's turns. */
  away?: boolean
  /** The game's line about what to do on your own turn. */
  sub?: string
}

export function TurnIndicator({ mine, name, away, sub }: TurnIndicatorProps) {
  const line = mine
    ? sub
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
        {line && <span className="sb-turn__sub">{line}</span>}
      </span>
    </div>
  )
}
