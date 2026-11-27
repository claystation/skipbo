import { useEffect, useRef } from 'react'
import { useSetting } from '../settings/settings'
import { playSound } from './sounds'

/** The warning cue plays when this many milliseconds are left in your turn. */
export const WARNING_MS = 10_000

/**
 * Plays a warning when ten seconds are left in the turn of the player who is
 * on the clock. The clock restarts after every card, so each new `endsAt`
 * schedules a fresh warning. With less than ten seconds left when the player
 * joins or reloads, it plays at once. Silent when sound is off.
 */
export function useTurnWarning(endsAt: number | null, mine: boolean) {
  const sound = useSetting('sound')
  const volume = useSetting('volume')
  // The end of the turn already warned about. Another snapshot of the same turn
  // (a rejoin, someone else's resume) moves `endsAt` by network jitter only.
  const warned = useRef<number | null>(null)
  useEffect(() => {
    if (!mine) warned.current = null // a new turn of yours is a new warning, however short turns are
    if (endsAt === null || !mine || !sound) return
    if (warned.current !== null && Math.abs(endsAt - warned.current) < 2_000)
      return
    const left = endsAt - Date.now()
    if (left <= 0) return
    const play = () => {
      warned.current = endsAt
      playSound('warning', volume)
    }
    if (left <= WARNING_MS) {
      play()
      return
    }
    const t = setTimeout(play, left - WARNING_MS)
    return () => clearTimeout(t)
    // Volume is read when the cue plays; changing it must not re-arm the warning.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [endsAt, mine, sound])
}
