import type { PointerEventHandler, ReactNode } from 'react'
import { AwayBanner } from '../../components/AwayBanner'
import { TableHeader } from '../../components/TableHeader'
import { Toast } from '../../components/Toast'
import { useReactionBubbles } from '../../components/useReactionBubbles'
import type { GameEvent, ShownReaction } from '../../net/store'
import type {
  ReactionId,
  RoomPlayer,
  RoomSettings,
  RummikubView,
  TileId,
} from '../../protocol/types'
import { Board, type SetState } from './Board'
import type { Target } from './draft'
import { Opponents } from './Opponents'
import { Pool } from './Pool'
import { Rack } from './Rack'
import { useRackSort } from './rackSort'
import { recap } from './recap'
import { rulesBadge } from './rules'
import { TableMotion } from './TableMotion'
import { useLastPlayed } from './tableDiff'

type PlayerInfo = Pick<RoomPlayer, 'name' | 'connected' | 'away'>

/** What makes the table playable: the turn as arranged here, and what to do with it. */
export interface RummikubControls {
  /** The sets and the rack as they are now, before anything is sent. */
  sets: TileId[][]
  rack: TileId[]
  selected: TileId[]
  /** Tiles placed this turn. */
  fresh?: ReadonlySet<TileId>
  setStates?: SetState[]
  /** The sets that can take the picked-up tiles. */
  targets?: number[]
  /** Not your turn: tiles can be looked at and sorted, not picked up. */
  disabled: boolean
  onToggle: (id: TileId) => void
  onMove: (to: Target) => void
  onPointerDown?: PointerEventHandler
  /** Tiles are following the pointer right now. */
  dragging?: boolean
  /** The turn's buttons, beside or under the rack. */
  actions?: ReactNode
}

export interface RummikubTableProps {
  view: RummikubView
  /** Indexed by seat. */
  players: PlayerInfo[]
  code: string
  /** The room's rules; anything but the defaults is shown as a badge. */
  rules?: RoomSettings
  /** When the current turn ends (this device's clock), or null/omitted without a turn timer. */
  turnEndsAt?: number | null
  /** Called by the "I'm back" button shown while the server plays your turns. */
  onResume?: () => void
  /** Without it the table is a static picture. */
  controls?: RummikubControls
  /** Quick reactions: the recent ones to show, and how to send one. */
  reactions?: {
    items: ShownReaction[]
    show: boolean
    onSend: (reaction: ReactionId) => void
  }
  /** Why the last move was refused. */
  problem?: { text: string; onDismiss: () => void }
  /** The latest snapshot's events, to animate what happened. */
  motion?: { events: GameEvent[]; seq: number }
}

const noop = () => {}

/** Pure table layout: opponents on top, the sets in the middle, your rack at the bottom. */
export function RummikubTable({
  view,
  players,
  code,
  rules,
  turnEndsAt,
  onResume,
  controls,
  reactions,
  problem,
  motion,
}: RummikubTableProps) {
  const bubbles = useReactionBubbles(reactions?.items ?? [], !!reactions?.show)
  const [sort, setSort] = useRackSort()
  const n = view.players.length
  const info = (seat: number): PlayerInfo =>
    players[seat] ?? {
      name: `Player ${seat + 1}`,
      connected: true,
      away: false,
    }
  const over = view.winner !== null
  // What you placed this turn; until then, what the last player put down.
  const lastPlayed = useLastPlayed(view)
  const marked = controls?.fresh?.size ? controls.fresh : lastPlayed
  const mine = view.current === view.you
  // Only your own turn, in a running game, can change anything.
  const active =
    controls && !controls.disabled && mine && !over ? controls : undefined

  const refusal = problem && (
    <Toast
      tone="error"
      title="Can’t do that"
      text={problem.text}
      onDismiss={problem.onDismiss}
    />
  )

  return (
    <main
      className={`rk-table${active?.dragging ? ' is-dragging' : ''}`}
      aria-label="Rummikub game table"
      onPointerDown={active?.onPointerDown}
    >
      <TableHeader
        brand={
          <>
            <h1 className="sb-vh">Clays Cijfer Polonaise</h1>
            <span className="sb-hud__brand rk-brand" aria-hidden="true">
              <span className="rk-brand__clays">Clays</span>
              <span className="rk-brand__l1">Cijfer</span>
              <span className="rk-brand__l2">Polonaise</span>
            </span>
          </>
        }
        code={code}
        badge={rules && rulesBadge(rules)}
        turn={{
          mine,
          name: info(view.current).name,
          away: info(view.current).away,
        }}
        turnSub={`Play tiles from your rack, or ${view.pool > 0 ? 'draw one' : 'pass'}`}
        over={
          over
            ? {
                title:
                  view.winner === view.you
                    ? 'You win!'
                    : `${info(view.winner!).name} wins!`,
                text: recap.winnerLine(
                  view,
                  info(view.winner!).name,
                  view.winner === view.you,
                ),
              }
            : undefined
        }
        turnEndsAt={turnEndsAt}
        you={view.you}
        nameOf={(seat) => info(seat).name}
        bubbles={bubbles}
        onReact={reactions?.show ? reactions.onSend : undefined}
      />

      {!over && onResume && info(view.you).away && (
        <AwayBanner onResume={onResume} />
      )}

      <Opponents
        opponents={Array.from({ length: n - 1 }, (_, k) => {
          const seat = (view.you + k + 1) % n
          return {
            seat,
            player: info(seat),
            view: view.players[seat],
            current: !over && view.current === seat,
            bubble: bubbles.get(seat)?.reaction,
          }
        })}
      />
      <Pool count={view.pool} />

      <Board
        sets={controls?.sets ?? view.table}
        selected={active?.selected}
        fresh={marked}
        setStates={controls?.setStates}
        targets={active?.targets}
        onToggle={active?.onToggle}
        onMove={active?.onMove}
      />

      <section
        className={`rk-mine${mine && !over ? ' is-turn' : ''}`}
        data-testid="my-area"
        data-my-turn={mine && !over ? 'true' : undefined}
        aria-label="Your tiles"
      >
        <Rack
          tiles={controls?.rack ?? view.players[view.you].rack ?? []}
          selected={active?.selected ?? []}
          disabled={!active}
          onToggle={active?.onToggle ?? noop}
          onSelectRack={() => active?.onMove({ kind: 'rack' })}
          sort={sort}
          onSort={setSort}
          actions={!over && controls?.actions}
        />
      </section>

      {motion ? (
        <TableMotion
          view={view}
          events={motion.events}
          seq={motion.seq}
          nameOf={(seat) => info(seat).name}
        >
          {refusal}
        </TableMotion>
      ) : (
        refusal && <div className="sb-toasts">{refusal}</div>
      )}
    </main>
  )
}
