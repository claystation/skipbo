import type { PlayerView, RoomPlayer } from '../protocol/types'
import { Card } from './Card'
import { DiscardPile, StockPile } from './Piles'

export interface OpponentPanelProps {
  player: Pick<RoomPlayer, 'name' | 'connected' | 'away'>
  view: PlayerView
  current?: boolean
}

export function OpponentPanel({ player, view, current }: OpponentPanelProps) {
  const status = player.away
    ? 'away'
    : !player.connected
      ? 'disconnected'
      : current
        ? 'playing'
        : null
  return (
    <section
      className="opponent"
      aria-label={player.name}
      data-current={current || undefined}
      data-connected={player.connected}
    >
      <header className="opponent__head">
        <span>{player.name}</span>
        {status && <span className="opponent__status">{status}</span>}
      </header>
      <div className="opponent__body">
        <StockPile count={view.stockCount} top={view.stockTop} />
        <div className="discard-piles">
          {view.discard.map((cards, i) => (
            <DiscardPile key={i} cards={cards} index={i} />
          ))}
        </div>
        <span className="opponent__status">
          {view.handCount} in hand
          <Card value={null} size="sm" />
        </span>
      </div>
    </section>
  )
}
