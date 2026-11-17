import type { CSSProperties } from 'react'
import type { GameView, RoomPlayer } from '../protocol/types'
import { Card } from './Card'
import { Hand } from './Hand'
import { OpponentPanel } from './OpponentPanel'
import { BuildPile, DiscardPile, DrawPile, StockPile } from './Pile'
import { Toast } from './Toast'
import { TurnIndicator } from './TurnIndicator'

type PlayerInfo = Pick<RoomPlayer, 'name' | 'connected' | 'away'>

export interface GameTableProps {
  view: GameView
  /** Indexed by seat. */
  players: PlayerInfo[]
  code: string
}

/** Where opponents sit, by player count, clockwise from your left. */
const slots: Record<number, string[]> = {
  2: ['top'],
  3: ['tl', 'tr'],
  4: ['left', 'top', 'right'],
}

/** Pure table layout: opponents around, shared piles in the middle, you at the bottom. */
export function GameTable({ view, players, code }: GameTableProps) {
  const n = view.players.length
  const info = (seat: number): PlayerInfo =>
    players[seat] ?? {
      name: `Player ${seat + 1}`,
      connected: true,
      away: false,
    }
  const me = view.players[view.you]
  const mine = view.current === view.you
  const over = view.winner !== null
  const opponents = Array.from(
    { length: n - 1 },
    (_, k) => (view.you + k + 1) % n,
  )
  return (
    <main
      className={`sb-table sb-table--${n}p`}
      aria-label="Skip-Bo game table"
    >
      <header className="sb-hud">
        <div className="sb-hud__left">
          <span className="sb-wordmark">Skip-Bo</span>
          <span className="sb-roomchip">
            <span>Room</span>
            <b>{code}</b>
          </span>
        </div>
        {over ? (
          <Toast
            tone="event"
            title={`${info(view.winner!).name} wins!`}
            text="The stock pile is empty."
          />
        ) : (
          <TurnIndicator
            mine={mine}
            name={info(view.current).name}
            away={info(view.current).away}
          />
        )}
      </header>

      <div className="sb-opps" style={{ '--n': n - 1 } as CSSProperties}>
        {opponents.map((seat, k) => (
          <OpponentPanel
            key={seat}
            seat={seat}
            slot={slots[n]?.[k]}
            player={info(seat)}
            view={view.players[seat]}
            current={!over && view.current === seat}
          />
        ))}
      </div>

      <section className="sb-center" aria-label="Build piles">
        <div className="sb-board">
          <DrawPile count={view.drawCount} />
          <div className="sb-draw-chip">
            <Card value={null} size="xs" />
            Draw pile <b>{view.drawCount}</b>
          </div>
          <div className="sb-board__sep" aria-hidden="true" />
          <div className="sb-board__builds">
            {view.build.map((height, i) => (
              <BuildPile key={i} height={height} index={i} />
            ))}
          </div>
        </div>
      </section>

      <section
        className={`sb-mine${mine && !over ? ' is-turn' : ''}`}
        aria-label="Your cards"
      >
        <div className="sb-mine__stock sb-ctx-md">
          <StockPile count={me.stockCount} top={me.stockTop} />
        </div>
        <div className="sb-mine__hand">
          <Hand cards={me.hand ?? []} waiting={!mine || over} />
        </div>
        <div className="sb-mine__discards sb-ctx-md">
          <div
            className="sb-discards"
            role="group"
            aria-label="Your discard piles"
          >
            {me.discard.map((cards, i) => (
              <DiscardPile key={i} cards={cards} index={i} />
            ))}
          </div>
        </div>
      </section>
    </main>
  )
}
