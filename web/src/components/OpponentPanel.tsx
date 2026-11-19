import type { PlayerView, RoomPlayer } from '../protocol/types'
import { Card } from './Card'
import { DiscardPile, StockPile } from './Pile'

export interface OpponentPanelProps {
  player: Pick<RoomPlayer, 'name' | 'connected' | 'away'>
  view: PlayerView
  seat: number
  current?: boolean
  /** Grid area on the table (`top`, `left`, `right`, `tl`, `tr`). */
  slot?: string
  /** Opens one of their discard piles in full. */
  onInspect?: (pile: number) => void
}

function status(player: OpponentPanelProps['player'], current?: boolean) {
  if (!player.connected && player.away)
    return { key: 'away', long: 'Away · server plays', short: 'Away' }
  if (!player.connected)
    return { key: 'grace', long: 'Disconnected', short: 'Offline' }
  if (current) return { key: 'turn', long: 'Their turn', short: 'Turn' }
  return { key: 'online', long: 'Connected', short: 'Online' }
}

export function OpponentPanel({
  player,
  view,
  seat,
  current,
  slot,
  onInspect,
}: OpponentPanelProps) {
  const st = status(player, current)
  const classes = ['sb-opp']
  if (slot) classes.push(`sb-opp--s-${slot}`)
  if (current) classes.push('is-turn')
  if (st.key === 'grace') classes.push('is-disconnected')
  if (st.key === 'away') classes.push('is-away')
  return (
    <section
      className={classes.join(' ')}
      data-seat={seat}
      aria-label={`${player.name}, ${st.long}, ${view.stockCount} cards in stock, ${view.handCount} in hand`}
    >
      <header className="sb-opp__head">
        <span className={`sb-avatar sb-seat-${seat}`} aria-hidden="true">
          {Array.from(player.name)[0]}
        </span>
        <span className="sb-opp__who">
          <strong className="sb-opp__name">{player.name}</strong>
          <span className={`sb-status sb-status--${st.key}`}>
            <span className="sb-status__long">{st.long}</span>
            <span className="sb-status__short">{st.short}</span>
          </span>
        </span>
      </header>
      <div className="sb-opp__body">
        <div className="sb-opp__stock">
          <StockPile count={view.stockCount} top={view.stockTop} size="sm" />
          <div className="sb-meta">
            <b>{view.stockCount}</b>
            <span>in stock</span>
          </div>
        </div>
        <div className="sb-opp__hand">
          <div className="sb-opp__fan" aria-hidden="true">
            {Array.from({ length: view.handCount }, (_, i) => (
              <Card key={i} value={null} size="xs" />
            ))}
          </div>
          <span className="sb-opp__mini-back" aria-hidden="true">
            <Card value={null} size="xs" />
          </span>
          <div className="sb-meta">
            <b>{view.handCount}</b>
            <span>in hand</span>
          </div>
        </div>
        <div
          className="sb-opp__discards"
          role="group"
          aria-label="Discard piles"
        >
          {view.discard.map((cards, i) => (
            <DiscardPile
              key={i}
              cards={cards}
              index={i}
              size="xs"
              onInspect={
                cards.length > 1 && onInspect ? () => onInspect(i) : undefined
              }
            />
          ))}
        </div>
      </div>
    </section>
  )
}
