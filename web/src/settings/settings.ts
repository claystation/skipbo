import { useSyncExternalStore } from 'react'

export interface Settings {
  sound: boolean
  /** 0..1 */
  volume: number
  theme: 'dark' | 'light'
  /** Forces reduced motion on top of the OS preference. */
  reduceMotion: boolean
  /** Show other players' quick reactions during a game. */
  showReactions: boolean
}

export const defaultSettings: Settings = {
  sound: true,
  volume: 0.6,
  theme: 'dark',
  reduceMotion: false,
  showReactions: true,
}

const KEY = 'skipbo.settings'

/** Reads stored settings, keeping only well-typed fields (storage is user-editable). */
export function loadSettings(storage: Pick<Storage, 'getItem'>): Settings {
  const out = { ...defaultSettings }
  try {
    const raw: unknown = JSON.parse(storage.getItem(KEY) ?? 'null')
    if (typeof raw !== 'object' || raw === null) return out
    const s = raw as Record<string, unknown>
    if (typeof s.sound === 'boolean') out.sound = s.sound
    if (typeof s.volume === 'number' && s.volume >= 0 && s.volume <= 1)
      out.volume = s.volume
    // A stored 'light' is ignored while the Light theme is hidden (#82); restore
    // `|| s.theme === 'light'` here when the picker comes back.
    if (s.theme === 'dark') out.theme = s.theme
    if (typeof s.reduceMotion === 'boolean') out.reduceMotion = s.reduceMotion
    if (typeof s.showReactions === 'boolean')
      out.showReactions = s.showReactions
  } catch {
    // unavailable or corrupt storage: fall back to the defaults
  }
  return out
}

function browserStorage(): Storage | null {
  try {
    return window.localStorage
  } catch {
    return null // blocked, e.g. private mode
  }
}

export interface SettingsStore {
  get(): Settings
  /** Applies a patch; `persist: false` keeps it in memory until the next `flush()` (e.g. mid slider drag). */
  set(patch: Partial<Settings>, persist?: boolean): void
  /** Writes pending in-memory changes (from `set(..., false)`) to storage. */
  flush(): void
  /** Re-reads storage (another tab changed it) and notifies if anything differs. */
  reload(): void
  subscribe(fn: () => void): () => void
}

const same = (a: Settings, b: Settings) =>
  (Object.keys(a) as (keyof Settings)[]).every((k) => a[k] === b[k])

export function createSettingsStore(
  storage: Pick<Storage, 'getItem' | 'setItem'> | null = browserStorage(),
): SettingsStore {
  let state = storage ? loadSettings(storage) : { ...defaultSettings }
  const listeners = new Set<() => void>()
  const notify = () => listeners.forEach((fn) => fn())
  let dirty = false // changed in memory (mid-drag) but not yet written
  const write = () => {
    dirty = false
    try {
      storage?.setItem(KEY, JSON.stringify(state))
    } catch {
      // quota or blocked: the setting still applies for this session
    }
  }
  const flush = () => {
    if (dirty) write()
  }
  return {
    get: () => state,
    set(patch, persist = true) {
      const next = { ...state, ...patch }
      if (same(next, state)) return
      state = next
      if (persist) write()
      else dirty = true
      notify()
    },
    flush,
    reload() {
      if (!storage) return
      const stored = loadSettings(storage)
      // Adopt the other tab's changes but keep a pending (unsaved) volume drag.
      const next = dirty ? { ...stored, volume: state.volume } : stored
      if (same(next, state)) return
      state = next
      notify()
    },
    subscribe(fn) {
      listeners.add(fn)
      return () => listeners.delete(fn)
    },
  }
}

export const settingsStore = createSettingsStore()

// Another tab changed the settings: adopt them so our next set() doesn't overwrite them.
if (typeof window !== 'undefined') {
  window.addEventListener('pagehide', () => settingsStore.flush())
  window.addEventListener('storage', (e) => {
    if (e.storageArea !== null && e.storageArea !== window.localStorage) return
    if (e.key === null || e.key === KEY) settingsStore.reload()
  })
}

/** One setting; re-renders only when that value changes (a volume drag leaves the table alone). */
export function useSetting<K extends keyof Settings>(key: K): Settings[K] {
  return useSyncExternalStore(
    settingsStore.subscribe,
    () => settingsStore.get()[key],
  )
}

export function useSettings(): Settings {
  return useSyncExternalStore(settingsStore.subscribe, settingsStore.get)
}

const motionQuery = '(prefers-reduced-motion: reduce)'

function subscribeMotion(fn: () => void) {
  const mq = window.matchMedia?.(motionQuery)
  mq?.addEventListener('change', fn)
  return () => mq?.removeEventListener('change', fn)
}

const osReducesMotion = () => window.matchMedia?.(motionQuery).matches ?? false

/** The one answer to "should this animate?": the in-app setting or the OS preference. */
export function useReducedMotion(): boolean {
  const forced = useSetting('reduceMotion')
  const os = useSyncExternalStore(subscribeMotion, osReducesMotion)
  return forced || os
}
