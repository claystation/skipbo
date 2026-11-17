export function TurnIndicator({ mine, name }: { mine: boolean; name: string }) {
  return (
    <span className="turn-indicator" data-mine={mine} role="status">
      {mine ? 'Your turn' : `${name}'s turn`}
    </span>
  )
}
