import { useEffect, useState } from 'react'

/** True for `ms` after `key` last changed; used to play a one-shot effect per snapshot. */
export function useRecent(key: unknown, ms: number): boolean {
  const [expired, setExpired] = useState<unknown>(null)
  useEffect(() => {
    const t = setTimeout(() => setExpired(key), ms)
    return () => clearTimeout(t)
  }, [key, ms])
  return expired !== key
}

export function prefersReducedMotion(): boolean {
  return (
    window.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false
  )
}
