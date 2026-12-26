import {
  Component,
  createRef,
  useLayoutEffect,
  useRef,
  useState,
  type ReactNode,
} from 'react'
import { Toast } from '../../components/Toast'
import { useRecent } from '../../motion/useRecent'
import type { GameEvent } from '../../net/store'
import type { RummikubView, TileId } from '../../protocol/types'
import { useReducedMotion } from '../../settings/settings'
import { describeEvent } from './describe'
import { newTiles } from './tableDiff'
import { Tile } from './Tile'

const SLIDE_MS = 420
const HOP_MS = 420
const FLIGHT_MS = 480
const STAGGER_MS = 60
/** However many tiles are played, the last hop has landed by now. */
const HOPS_DONE_MS = 1400
const EASING = 'cubic-bezier(0.22, 0.8, 0.3, 1)'

interface Point {
  x: number
  y: number
}

function centre(el: Element): Point {
  const r = el.getBoundingClientRect()
  return { x: r.left + r.width / 2, y: r.top + r.height / 2 }
}

/**
 * Where the table's tiles are, measured against the board's scroll content, so
 * that scrolling is not mistaken for movement.
 */
function boardTiles(root: Element): Map<TileId, { el: Element; at: Point }> {
  const out = new Map<TileId, { el: Element; at: Point }>()
  const content = root.querySelector('.rk-board__sets')
  if (!content) return out
  const origin = content.getBoundingClientRect()
  content.querySelectorAll('[data-tile]').forEach((el) => {
    const c = centre(el)
    out.set(Number(el.getAttribute('data-tile')), {
      el,
      at: { x: c.x - origin.left, y: c.y - origin.top },
    })
  })
  return out
}

/** The tile your own draw added to your rack. */
function drawnTile(prev: RummikubView, next: RummikubView): TileId | undefined {
  const before = new Set(prev.players[prev.you]?.rack)
  return next.players[next.you]?.rack?.find((id) => !before.has(id))
}

interface AnimatorProps {
  view: RummikubView
  events: GameEvent[]
  seq: number
  still: boolean
  children?: ReactNode
}

type Before = Map<TileId, { at: Point }>

/**
 * Moves the tiles React has just rendered from where they were (FLIP). A class,
 * because only getSnapshotBeforeUpdate can measure before the DOM changes. It
 * animates with the Web Animations API alone, so no style stays behind.
 */
class Animator extends Component<AnimatorProps> {
  private layer = createRef<HTMLDivElement>()
  private running: Animation[] = []

  getSnapshotBeforeUpdate(prev: AnimatorProps): Before | null {
    if (prev.seq === this.props.seq) return null
    this.stop() // a running transform would falsify the measurement
    const root = this.layer.current?.parentElement
    return root ? boardTiles(root) : null
  }

  componentDidUpdate(
    prev: AnimatorProps,
    _state: unknown,
    before: Before | null,
  ) {
    const root = this.layer.current?.parentElement
    const { view, events, still } = this.props
    if (still) return this.stop()
    if (!before || !root) return
    const after = boardTiles(root)

    for (const [id, { el, at }] of after) {
      const from = before.get(id)?.at
      if (!from) continue
      const dx = from.x - at.x
      const dy = from.y - at.y
      if (Math.abs(dx) < 1 && Math.abs(dy) < 1) continue
      this.animate(
        el,
        [{ transform: `translate(${dx}px, ${dy}px)` }, { transform: 'none' }],
        { duration: SLIDE_MS, easing: EASING },
      )
    }

    // Tiles already on the board (your own play) are in place: no hop.
    const arrived = newTiles(prev.view.table, view.table).filter(
      (id) => !before.has(id),
    )
    const step = Math.min(
      STAGGER_MS,
      (HOPS_DONE_MS - HOP_MS) / Math.max(1, arrived.length - 1),
    )
    arrived.forEach((id, i) => {
      const el = after.get(id)?.el
      if (!el) return
      this.animate(
        el,
        [
          { transform: 'translateY(-45%) scale(1.15)', opacity: 0 },
          { transform: 'translateY(-30%) scale(1.1)', opacity: 1, offset: 0.3 },
          { transform: 'translateY(0) scale(0.96)', offset: 0.75 },
          { transform: 'none', opacity: 1 },
        ],
        {
          duration: HOP_MS,
          delay: i * step,
          easing: EASING,
          fill: 'backwards',
        },
      )
    })

    if (events.some((e) => e.kind === 'tile_drawn' && e.seat === view.you)) {
      const id = drawnTile(prev.view, view)
      const pool = root.querySelector('.rk-pool__back')
      const el = root.querySelector(
        `[data-testid="my-rack"] [data-tile="${id}"]`,
      )
      if (!pool || !el) return
      const a = centre(pool)
      const b = centre(el)
      this.animate(
        el,
        [
          {
            transform: `translate(${a.x - b.x}px, ${a.y - b.y}px) scale(0.6)`,
          },
          { transform: 'none' },
        ],
        { duration: FLIGHT_MS, easing: EASING },
      )
    }
  }

  componentWillUnmount() {
    this.stop()
  }

  private animate(
    el: Element,
    frames: Keyframe[],
    options: KeyframeAnimationOptions,
  ) {
    if (typeof el.animate !== 'function') return
    this.running.push(el.animate(frames, options))
  }

  private stop() {
    this.running.forEach((a) => a.cancel())
    this.running = []
  }

  render() {
    return (
      <div className="rk-motion" ref={this.layer} aria-hidden="true">
        {this.props.children}
      </div>
    )
  }
}

/** A face-down tile from the pool to an opponent: which one it is, nobody says. */
function Flight({ seat, index }: { seat: number; index: number }) {
  const ref = useRef<HTMLDivElement>(null)
  // Gone once it has landed: no hidden tile or inline style stays behind.
  const [done, setDone] = useState(false)
  useLayoutEffect(() => {
    const el = ref.current
    const layer = el?.parentElement
    const root = layer?.parentElement
    if (!el || !layer || !root || typeof el.animate !== 'function') return
    const from = root.querySelector('.rk-pool__back')
    const to =
      root.querySelector(`[data-seat="${seat}"] .rk-opp__rack`) ??
      root.querySelector(`[data-seat="${seat}"]`)
    if (!from || !to) return
    const origin = layer.getBoundingClientRect()
    const a = centre(from)
    const b = centre(to)
    el.style.left = `${a.x - origin.left}px`
    el.style.top = `${a.y - origin.top}px`
    const end = `translate(calc(-50% + ${b.x - a.x}px), calc(-50% + ${b.y - a.y}px))`
    const move = el.animate(
      [
        { transform: 'translate(-50%, -50%)', opacity: 1 },
        { transform: end, opacity: 1, offset: 0.85 },
        { transform: end, opacity: 0 },
      ],
      {
        duration: FLIGHT_MS,
        delay: index * STAGGER_MS,
        easing: EASING,
        fill: 'both',
      },
    )
    move.onfinish = () => setDone(true)
    return () => move.cancel()
  }, [seat, index])
  if (done) return null
  return (
    <div
      ref={ref}
      className="rk-flight"
      style={{ opacity: 0 }} // stays invisible if the animation cannot run
    >
      <Tile id={null} size="sm" />
    </div>
  )
}

export interface TableMotionProps {
  view: RummikubView
  /** Events that led to the current snapshot. */
  events: GameEvent[]
  /** Changes with every snapshot. */
  seq: number
  nameOf: (seat: number) => string
  /** Toasts to stack with the banner (one container, so they never overlap). */
  children?: ReactNode
}

/**
 * Everything that reacts to a new snapshot: tiles hop and slide, a drawn tile
 * flies from the pool, toasts and a live region say what happened. Movement is
 * skipped under reduced motion; the words are not.
 */
export function TableMotion({
  view,
  events,
  seq,
  nameOf,
  children,
}: TableMotionProps) {
  const still = useReducedMotion()
  const recent = useRecent(seq, 1800)
  const [mountSeq] = useState(seq)
  const [snap, setSnap] = useState<{
    seq: number
    view: RummikubView
    drawn?: TileId
  }>({ seq, view })
  if (snap.seq !== seq)
    setSnap({ seq, view, drawn: drawnTile(snap.view, view) })

  const you = view.you
  const say = (e: GameEvent) => describeEvent(e, nameOf, you, snap.drawn)
  const spoken = events
    .map(say)
    .filter((t) => t !== null)
    .join('. ')
  const myTurn = events.some((e) => e.kind === 'turn_changed' && e.seat === you)
  // The turn pill already says whose turn it is: the toast says what led to it.
  const before = events.find(
    (e) =>
      e.seat !== you &&
      (e.kind === 'tiles_played' ||
        e.kind === 'tile_drawn' ||
        e.kind === 'turn_passed'),
  )
  const timeout = events.find((e) => e.kind === 'turn_timeout')
  // What the server did for them follows the timeout.
  const forced = events.find(
    (e) =>
      (e.kind === 'tile_drawn' || e.kind === 'turn_passed') &&
      e.seat === timeout?.seat,
  )
  // Events on screen at mount (a reload) are history: nothing flies.
  const drawers =
    still || seq === mountSeq
      ? []
      : events.filter((e) => e.kind === 'tile_drawn' && e.seat !== you)

  return (
    <>
      <Animator view={view} events={events} seq={seq} still={still}>
        {drawers.map((e, i) => (
          <Flight key={`${seq}-${i}`} seat={e.seat!} index={i} />
        ))}
      </Animator>
      <div className="sb-vh" role="log" aria-live="polite" aria-atomic="true">
        {spoken}
      </div>
      <div className="sb-toasts">
        {/* A timeout has its own toast, which tells what happened. */}
        {recent && myTurn && !timeout && (
          <Toast
            tone="event"
            title="Your turn"
            text={
              before
                ? `${say(before)}.`
                : view.pool > 0
                  ? 'Play tiles from your rack, or draw one.'
                  : 'Play tiles from your rack, or pass.'
            }
          />
        )}
        {recent && timeout?.seat !== undefined && (
          <Toast
            tone="event"
            title={say(timeout)!}
            text={forced ? `${say(forced)}.` : 'The server played the turn.'}
          />
        )}
        {children}
      </div>
    </>
  )
}
