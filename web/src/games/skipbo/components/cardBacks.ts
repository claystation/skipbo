import { useEffect, useState } from 'react'

/**
 * Operator-supplied card-back images, listed by the server at
 * /card-backs/index.json (empty or missing = built-in design).
 */
let images: string[] = []
const listeners = new Set<() => void>()
let loading: Promise<void> | undefined

/** Fetches the image list once; failures leave the built-in design in place. */
export function loadCardBacks(fetcher: typeof fetch = fetch): Promise<void> {
  loading ??= fetcher('/card-backs/index.json')
    .then((r) => {
      if (r.status === 404) return [] // feature not configured on this server: nothing to retry
      if (!r.ok) throw new Error(String(r.status))
      return r.json()
    })
    .then((names: unknown) => {
      images = Array.isArray(names)
        ? names
            .filter((n): n is string => typeof n === 'string')
            .map((n) => `/card-backs/${encodeURIComponent(n)}`)
        : []
      listeners.forEach((l) => l())
    })
    .catch(() => {
      loading = undefined // a later call may retry; the built-in back stays meanwhile
    })
  return loading
}

/** Test hook: replaces the list and forgets any earlier load. */
export function setCardBacksForTest(list: string[]) {
  images = list
  loading = undefined
  listeners.forEach((l) => l())
}

function pick(): string | undefined {
  return images[Math.floor(Math.random() * images.length)]
}

/**
 * Picks a random back image when the card mounts (so each newly shown card
 * back gets a fresh pick), and keeps it for the card's lifetime. If the list
 * arrives after mount, the pick is made then. A changed `repickKey` (e.g. the
 * draw pile's count) draws a fresh pick, so a pile shows a new back per card.
 */
export function useCardBack(
  enabled: boolean,
  repickKey?: unknown,
): string | undefined {
  const [img, setImg] = useState<string | undefined>(() =>
    enabled ? pick() : undefined,
  )
  useEffect(() => {
    if (!enabled) return
    const fill = () => setImg((cur) => cur ?? pick())
    fill()
    listeners.add(fill)
    return () => {
      listeners.delete(fill)
      setImg(undefined) // a card turned face-up and back later gets a fresh pick
    }
  }, [enabled, repickKey])
  return enabled ? img : undefined
}

/** Loads the list, retrying a few times with backoff if the server is not reachable yet. */
export async function loadCardBacksWithRetry(delaysMs = [2000, 5000, 15000]) {
  for (const d of [0, ...delaysMs]) {
    if (d) await new Promise((r) => setTimeout(r, d))
    await loadCardBacks()
    if (loading) return // a successful load stays cached; a failure clears it
  }
}
