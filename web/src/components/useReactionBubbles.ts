import { useEffect, useRef, useState } from 'react'
import type { ShownReaction } from '../net/store'

export const BUBBLE_MS = 3000

/**
 * The reaction each seat is currently showing, by seat. A bubble disappears
 * after BUBBLE_MS or when the seat sends another. Reactions that already
 * existed when the table mounted are not replayed, and nothing shows while disabled.
 */
export function useReactionBubbles(
  reactions: ShownReaction[],
  enabled: boolean,
): Map<number, ShownReaction> {
  const [active, setActive] = useState<Map<number, ShownReaction>>(new Map())
  const seen = useRef(reactions.at(-1)?.id ?? 0)
  const timers = useRef(new Set<ReturnType<typeof setTimeout>>())

  useEffect(() => {
    const fresh = reactions.filter((r) => r.id > seen.current)
    if (fresh.length === 0) return
    seen.current = fresh[fresh.length - 1].id
    if (!enabled) return
    setActive((prev) => {
      const next = new Map(prev)
      for (const r of fresh) next.set(r.seat, r)
      return next
    })
    for (const r of fresh) {
      const t = setTimeout(() => {
        timers.current.delete(t)
        setActive((prev) => {
          if (prev.get(r.seat)?.id !== r.id) return prev // replaced by a newer one
          const next = new Map(prev)
          next.delete(r.seat)
          return next
        })
      }, BUBBLE_MS)
      timers.current.add(t)
    }
  }, [reactions, enabled])

  useEffect(() => {
    const all = timers.current
    return () => all.forEach(clearTimeout)
  }, [])

  return enabled ? active : new Map()
}
