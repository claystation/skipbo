import { useState, type CSSProperties } from 'react'
import type {
  SkipboView,
  ReactionId,
  RoomPlayer,
  RoomSettings,
} from '../../../protocol/types'
import type { ShownReaction } from '../../../net/store'
import { rulesBadge } from './rules'
import { TurnClock } from '../../../components/TurnClock'
import { ReactionBubble } from '../../../components/ReactionBubble'
import { ReactionPicker } from '../../../components/ReactionPicker'
import { REACTIONS } from '../../../components/reactions'
import { useReactionBubbles } from '../../../components/useReactionBubbles'
import { Card } from './Card'
import { DiscardViewer } from './DiscardViewer'
import { Hand } from './Hand'
import { OpponentPanel } from './OpponentPanel'
import { BuildPile, DiscardPile, DrawPile, StockPile } from './Pile'
import type { TableControls } from '../interaction/useTableControls'
import { TableMotion, type Motion } from '../motion/TableMotion'
import { useRecent } from '../../../motion/useRecent'
import { Toast } from '../../../components/Toast'
import { TurnIndicator } from '../../../components/TurnIndicator'

type PlayerInfo = Pick<RoomPlayer, 'name' | 'connected' | 'away'>

export interface GameTableProps {
  view: SkipboView
  /** Indexed by seat. */
  players: PlayerInfo[]
  code: string
  /** The room's rules; a non-classic preset is shown as a badge. */
  rules?: RoomSettings
  /** When the current turn ends (this device's clock), or null/omitted without a turn timer. */
  turnEndsAt?: number | null
  /** Called by the "I'm back" button shown while the server plays your turns. */
  onResume?: () => void
  /** Makes the table playable; without it the table is a static picture. */
  controls?: TableControls
  /** Events behind this snapshot, for animation; omit for a static table. */
  motion?: Motion
  /** Quick reactions: the recent ones to show, and how to send one. Omit for a static table. */
  reactions?: {
    items: ShownReaction[]
    show: boolean
    onSend: (reaction: ReactionId) => void
  }
  /** Why the last move was refused. */
  problem?: { text: string; onDismiss: () => void }
}

/** Where opponents sit, by player count, clockwise from your left. */
const slots: Record<number, string[]> = {
  2: ['top'],
  3: ['tl', 'tr'],
  4: ['left', 'top', 'right'],
}

/** Pure table layout: opponents around, shared piles in the middle, you at the bottom. */
export function GameTable({
  view,
  players,
  code,
  rules,
  turnEndsAt,
  onResume,
  controls,
  motion,
  reactions,
  problem,
}: GameTableProps) {
  const bubbles = useReactionBubbles(reactions?.items ?? [], !!reactions?.show)
  const n = view.players.length
  const info = (seat: number): PlayerInfo =>
    players[seat] ?? {
      name: `Player ${seat + 1}`,
      connected: true,
      away: false,
    }
  const me = view.players[view.you]
  // A completed pile is already empty in the snapshot; keep showing its 12 while it bursts.
  const justCleared = useRecent(motion?.seq, 900)
  const clearing = new Set(
    justCleared
      ? motion?.events.flatMap((e) =>
          e.kind === 'pile_cleared' ? [e.pile] : [],
        )
      : [],
  )
  const [viewing, setViewing] = useState<number>()
  const mine = view.current === view.you
  const over = view.winner !== null
  // The game ending closes the pile viewer (and keeps it closed afterwards).
  if (over && viewing !== undefined) setViewing(undefined)
  const opponents = Array.from(
    { length: n - 1 },
    (_, k) => (view.you + k + 1) % n,
  )
  const problemToast = problem && (
    <Toast
      tone="error"
      title="Can’t do that"
      text={problem.text}
      onDismiss={problem.onDismiss}
    />
  )
  return (
    <main
      className={`sb-table sb-table--${n}p`}
      aria-label="Skip-Bo game table"
      onPointerDown={controls?.onPointerDown}
    >
      <header className="sb-hud">
        <div className="sb-hud__left">
          <h1 className="sb-vh">Skip-Bo</h1>
          <span className="sb-hud__brand" aria-hidden="true">
            <span className="sb-hud__clays">Clays</span>
            <span className="sb-hud__l1">SkipBo</span>
            <span className="sb-hud__l2">Paradijs</span>
          </span>
          <span className="sb-roomchip">
            <span>Room</span>
            <b>{code}</b>
          </span>
          {rules && rulesBadge(rules) && (
            <span className="sb-roomchip">
              <span>Rules</span>
              <b>{rulesBadge(rules)}</b>
            </span>
          )}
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
        <div className="sb-hud__right">
          {!over && <TurnClock endsAt={turnEndsAt ?? null} mine={mine} />}
          {bubbles.get(view.you) && (
            <ReactionBubble reaction={bubbles.get(view.you)!.reaction} />
          )}
          {reactions?.show && !over && (
            <ReactionPicker onSend={reactions.onSend} />
          )}
        </div>
      </header>
      {/* Spoken for screen readers; the bubbles themselves are visual only. */}
      <div className="sb-vh" aria-live="polite">
        {[...bubbles.values()].map((b) => (
          <span key={b.id}>
            {b.seat === view.you ? 'You' : info(b.seat).name}:{' '}
            {REACTIONS[b.reaction].label}
          </span>
        ))}
      </div>

      {!over && onResume && info(view.you).away && (
        <div className="sb-banner" role="alert">
          <span>
            You ran out of time twice. The server is playing your turns.
          </span>
          <button
            type="button"
            className="sb-btn sb-btn--primary"
            onClick={onResume}
          >
            I’m back
          </button>
        </div>
      )}

      <div className="sb-opps" style={{ '--n': n - 1 } as CSSProperties}>
        {opponents.map((seat, k) => (
          <OpponentPanel
            key={seat}
            seat={seat}
            slot={slots[n]?.[k]}
            player={info(seat)}
            view={view.players[seat]}
            current={!over && view.current === seat}
            bubble={bubbles.get(seat)?.reaction}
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
              <BuildPile
                key={i}
                height={clearing.has(i) ? 12 : height}
                clearing={clearing.has(i)}
                index={i}
                dropId={`build:${i}`}
                legal={controls?.legalBuild[i]}
                onSelect={
                  controls?.selection
                    ? () => controls.drop({ kind: 'build', index: i })
                    : undefined
                }
              />
            ))}
          </div>
        </div>
      </section>

      <section
        className={`sb-mine${mine && !over ? ' is-turn' : ''}`}
        data-testid="my-cards"
        data-my-turn={mine && !over ? 'true' : undefined}
        aria-label="Your cards"
      >
        <div className="sb-mine__stock sb-ctx-md">
          <StockPile
            count={me.stockCount}
            top={me.stockTop}
            dragId="stock"
            selected={controls?.selection?.kind === 'stock'}
            onSelect={
              controls && !controls.disabled && me.stockTop !== null
                ? () => controls.select({ kind: 'stock' })
                : undefined
            }
          />
        </div>
        <div className="sb-mine__hand">
          <Hand
            cards={me.hand ?? []}
            waiting={!mine || over}
            selected={
              controls?.selection?.kind === 'hand'
                ? controls.selection.index
                : null
            }
            dragId={(i) => `hand:${i}`}
            onSelect={
              controls && !controls.disabled
                ? (index) => controls.select({ kind: 'hand', index })
                : undefined
            }
          />
          {controls && !controls.disabled && me.handCount === 0 && (
            <button
              type="button"
              className="sb-btn sb-btn--primary"
              onClick={controls.pass}
            >
              Pass turn
            </button>
          )}
        </div>
        <div className="sb-mine__discards sb-ctx-md">
          <div
            className="sb-discards"
            role="group"
            aria-label="Your discard piles"
          >
            {me.discard.map((cards, i) => (
              <DiscardPile
                key={i}
                cards={cards}
                index={i}
                dropId={`discard:${i}`}
                dragId={cards.length ? `discard:${i}` : undefined}
                onInspect={() => setViewing(i)}
                legal={controls?.discarding}
                selected={
                  controls?.selection?.kind === 'discard' &&
                  controls.selection.index === i
                }
                onSelect={
                  !controls || controls.disabled
                    ? undefined
                    : controls.discarding
                      ? () => controls.drop({ kind: 'discard', index: i })
                      : cards.length
                        ? () => controls.select({ kind: 'discard', index: i })
                        : undefined
                }
              />
            ))}
          </div>
        </div>
      </section>

      {viewing !== undefined && (
        <DiscardViewer
          owner="Your"
          index={viewing}
          cards={view.players[view.you].discard[viewing] ?? []}
          onClose={() => setViewing(undefined)}
        />
      )}

      {motion ? (
        <TableMotion
          {...motion}
          you={view.you}
          nameOf={(seat) => info(seat).name}
        >
          {problemToast}
        </TableMotion>
      ) : (
        problemToast && <div className="sb-toasts">{problemToast}</div>
      )}
      {controls?.ghost && (
        <div
          className="sb-ghost sb-ctx-lg"
          style={{ left: controls.ghost.x, top: controls.ghost.y }}
        >
          <Card value={controls.ghost.value} />
        </div>
      )}
    </main>
  )
}
