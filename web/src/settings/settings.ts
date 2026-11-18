import { useSyncExternalStore } from 'react'

export interface Settings {
  sound: boolean
  /** 0..1 */
  volume: number
  theme: 'dark' | 'light'
  /** Forces reduced motion on top of the OS preference. */
  reduceMotion: boolean
}

export const defaultSettings: Settings = {
  sound: true,
  volume: 0.6,
  theme: 'dark',
  reduceMotion: false,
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
    if (s.theme === 'dark' || s.theme === 'light') out.theme = s.theme
    if (typeof s.reduceMotion === 'boolean') out.reduceMotion = s.reduceMotion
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
  set(patch: Partial<Settings>): void
  subscribe(fn: () => void): () => void
}

export function createSettingsStore(
  storage: Pick<Storage, 'getItem' | 'setItem'> | null = browserStorage(),
): SettingsStore {
  let state = storage ? loadSettings(storage) : { ...defaultSettings }
  const listeners = new Set<() => void>()
  return {
    get: () => state,
    set(patch) {
      const next = { ...state, ...patch }
      if (
        (Object.keys(next) as (keyof Settings)[]).every(
          (k) => next[k] === state[k],
        )
      )
        return
      state = next
      try {
        storage?.setItem(KEY, JSON.stringify(state))
      } catch {
        // quota or blocked: the setting still applies for this session
      }
      listeners.forEach((fn) => fn())
    },
    subscribe(fn) {
      listeners.add(fn)
      return () => listeners.delete(fn)
    },
  }
}

export const settingsStore = createSettingsStore()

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
