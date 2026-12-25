import { useLayoutEffect, useMemo, useRef, type ReactNode } from 'react'
import { Card } from '../components/Card'
import { Toast } from '../../../components/Toast'
import type { GameEvent } from '../../../net/store'
import { describeEvent } from './describe'
import { useReducedMotion } from '../../../settings/settings'
import { useRecent } from '../../../motion/useRecent'

export interface Motion {
  /** Events that led to the current snapshot. */
  events: GameEvent[]
  /** Changes with every snapshot. */
  seq: number
}

const FLIGHT_MS = 420
const STAGGER_MS = 160

function centre(el: Element) {
  const r = el.getBoundingClientRect()
  return { x: r.left + r.width / 2, y: r.top + r.height / 2 }
}

/** Where a seat's cards come from and where its discards land. */
function seatAnchor(seat: number, you: number): Element | null {
  return seat === you
    ? document.querySelector('.sb-mine__hand')
    : document.querySelector(`[data-seat="${seat}"]`)
}

function flightTarget(ev: GameEvent, you: number): Element | null {
  if (ev.kind === 'card_played')
    return document.querySelector(`[data-target="build:${ev.pile}"]`)
  if (ev.seat === you)
    return document.querySelector(`[data-target="discard:${ev.pile}"]`)
  return document.querySelector(
    `[data-seat="${ev.seat}"] .sb-opp__discards, [data-seat="${ev.seat}"]`,
  )
}

/** A card that flies from a player to the pile it was played on. */
function Flight({
  ev,
  you,
  index,
}: {
  ev: GameEvent
  you: number
  index: number
}) {
  const ref = useRef<HTMLDivElement>(null)
  useLayoutEffect(() => {
    const el = ref.current
    if (!el || typeof el.animate !== 'function') return
    const from = ev.seat === undefined ? null : seatAnchor(ev.seat, you)
    const to = flightTarget(ev, you)
    if (!from || !to) return
    const a = centre(from)
    const b = centre(to)
    el.style.left = `${a.x}px`
    el.style.top = `${a.y}px`
    const move = el.animate(
      [
        { transform: 'translate(-50%, -50%) scale(1)', opacity: 1 },
        {
          transform: `translate(calc(-50% + ${b.x - a.x}px), calc(-50% + ${b.y - a.y}px)) scale(0.92)`,
          opacity: 1,
          offset: 0.85,
        },
        {
          transform: `translate(calc(-50% + ${b.x - a.x}px), calc(-50% + ${b.y - a.y}px)) scale(0.92)`,
          opacity: 0,
        },
      ],
      {
        duration: FLIGHT_MS,
        delay: index * STAGGER_MS,
        easing: 'cubic-bezier(0.22, 0.8, 0.3, 1)',
        fill: 'both',
      },
    )
    return () => move.cancel()
  }, [ev, you, index])
  return (
    <div
      ref={ref}
      className="sb-flight sb-ctx-md"
      style={{ opacity: 0 }} // stays invisible if the animation cannot run
      aria-hidden="true"
    >
      <Card value={ev.card ?? null} />
    </div>
  )
}

export interface TableMotionProps extends Motion {
  /** Toasts to stack with the banner (they share one container so they never overlap). */
  children?: ReactNode
  you: number
  nameOf: (seat: number) => string
}

/**
 * Everything that reacts to events rather than to state: card flights, the
 * "your turn" banner and a live region that says what happened. Flights are
 * skipped under reduced motion; the live region and banner are not.
 */
export function TableMotion({
  events,
  seq,
  you,
  nameOf,
  children,
}: TableMotionProps) {
  const fresh = useRecent(seq, 1800)
  const reduced = useReducedMotion()
  const flights = useMemo(
    () =>
      events.filter(
        (e) => e.kind === 'card_played' || e.kind === 'card_discarded',
      ),
    [events],
  )
  const spoken = useMemo(
    () =>
      events
        .map((e) => describeEvent(e, nameOf, you))
        .filter((t): t is string => t !== null)
        .join('. '),
    [events, nameOf, you],
  )
  const myTurn = events.some((e) => e.kind === 'turn_changed' && e.seat === you)
  const timedOut = events.find((e) => e.kind === 'turn_timeout')
  return (
    <>
      {!reduced &&
        flights.map((ev, i) => (
          <Flight key={`${seq}-${i}`} ev={ev} you={you} index={i} />
        ))}
      <div className="sb-vh" role="log" aria-live="polite" aria-atomic="true">
        {spoken}
      </div>
      <div className="sb-toasts">
        {fresh && myTurn && (
          <Toast
            tone="event"
            title="Your turn"
            text="Play a card or discard."
          />
        )}
        {fresh && timedOut?.seat !== undefined && (
          <Toast
            tone="event"
            title={
              timedOut.seat === you
                ? 'You ran out of time'
                : `${nameOf(timedOut.seat)} ran out of time`
            }
            text="The server played the turn."
          />
        )}
        {children}
      </div>
    </>
  )
}
