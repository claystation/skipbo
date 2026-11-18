import { useEffect, useRef } from 'react'
import type { GameEvent } from '../net/store'
import { useSetting } from '../settings/settings'
import { playSound, unlockAudio, type SoundKind } from './sounds'

/** One cue per snapshot: the most notable thing that happened wins. */
export function soundFor(events: GameEvent[], you: number): SoundKind | null {
  if (events.some((e) => e.kind === 'pile_cleared')) return 'clear'
  if (events.some((e) => e.kind === 'turn_changed' && e.seat === you))
    return 'turn'
  if (
    events.some((e) => e.kind === 'card_played' || e.kind === 'card_discarded')
  )
    return 'card'
  return null
}

/** Plays a sound for each new snapshot's events, unless muted. */
export function useEventSounds(events: GameEvent[], seq: number, you: number) {
  const sound = useSetting('sound')
  const volume = useSetting('volume')
  // Events already on screen at mount (a resume or reload) are history, not news.
  const played = useRef(seq)
  // Browsers keep audio locked until a gesture; unlock on the player's first one.
  useEffect(() => {
    const events = ['pointerdown', 'keydown'] as const
    const off = () => events.forEach((t) => window.removeEventListener(t, on))
    const on = () => {
      unlockAudio()
      off()
    }
    events.forEach((t) => window.addEventListener(t, on))
    return off
  }, [])
  useEffect(() => {
    if (played.current === seq) return
    played.current = seq
    if (!sound) return
    const kind = soundFor(events, you)
    if (kind) playSound(kind, volume)
    // Only a new snapshot is a new event; a volume change must not replay it.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [seq])
}
