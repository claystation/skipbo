import { useSyncExternalStore } from 'react'

const WARN_SECONDS = 10

const TICK_MS = 250

const subscribeToTicks = (onTick: () => void) => {
  const t = setInterval(onTick, TICK_MS)
  return () => clearInterval(t)
}
const noSubscription = () => () => {}
/** The current time in ticks; read fresh on every render, so a new `endsAt` never shows a stale value. */
const nowTicks = () => Math.floor(Date.now() / TICK_MS)

/** Whole seconds left until `endsAt`, never below 0; re-rendered four times a second while timed. */
function useSecondsLeft(endsAt: number | null): number | null {
  const ticks = useSyncExternalStore(
    endsAt === null ? noSubscription : subscribeToTicks,
    nowTicks,
  )
  return endsAt === null
    ? null
    : Math.max(0, Math.ceil((endsAt - ticks * TICK_MS) / 1000))
}

/**
 * The turn countdown. `mine` says it is your clock: that is the one that
 * announces the last ten seconds to screen readers (once, not every second).
 */
export function TurnClock({
  endsAt,
  mine,
}: {
  endsAt: number | null
  mine: boolean
}) {
  const left = useSecondsLeft(endsAt)
  // At 0:00 the next snapshot normally arrives at once; if the server stopped
  // the clock instead (every player is away), a frozen 0:00 would only mislead.
  if (left === null || left === 0) return null
  const urgent = left <= WARN_SECONDS
  return (
    <span
      className={`sb-clock${urgent ? ' is-urgent' : ''}${mine ? ' is-mine' : ''}`}
      role="timer"
      aria-label="Time left in this turn"
    >
      <span aria-hidden="true">
        {Math.floor(left / 60)}:{String(left % 60).padStart(2, '0')}
      </span>
      {mine && urgent && (
        <span className="sb-vh" role="alert">
          {WARN_SECONDS} seconds left
        </span>
      )}
    </span>
  )
}
