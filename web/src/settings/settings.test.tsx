import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import {
  createSettingsStore,
  defaultSettings,
  loadSettings,
  settingsStore,
} from './settings'
import { SettingsButton } from './SettingsPanel'
import { soundFor } from '../sound/useEventSounds'
import type { GameEvent } from '../net/store'

const memory = (initial?: string) => {
  const data = new Map<string, string>()
  if (initial !== undefined) data.set('skipbo.settings', initial)
  return {
    getItem: (k: string) => data.get(k) ?? null,
    setItem: (k: string, v: string) => void data.set(k, v),
  }
}

afterEach(() => {
  settingsStore.set(defaultSettings)
  localStorage.clear()
})

describe('settings store', () => {
  it('starts from defaults and persists changes', () => {
    const storage = memory()
    const store = createSettingsStore(storage)
    expect(store.get()).toEqual(defaultSettings)
    store.set({ sound: false, volume: 0.2 })
    expect(loadSettings(storage)).toMatchObject({ sound: false, volume: 0.2 })
  })

  it('ignores corrupt or ill-typed stored values', () => {
    expect(loadSettings(memory('not json'))).toEqual(defaultSettings)
    expect(
      loadSettings(memory('{"sound":"yes","volume":7,"theme":"neon"}')),
    ).toEqual(defaultSettings)
  })

  it('defaults reactions on and reads a stored choice', () => {
    expect(loadSettings(memory()).showReactions).toBe(true)
    expect(loadSettings(memory('{"showReactions":false}')).showReactions).toBe(
      false,
    )
  })

  it('falls back to Dark for a stored Light theme while Light is hidden', () => {
    expect(loadSettings(memory('{"theme":"light"}')).theme).toBe('dark')
  })

  it('still works when storage throws', () => {
    const store = createSettingsStore({
      getItem: () => {
        throw new Error('blocked')
      },
      setItem: () => {
        throw new Error('blocked')
      },
    })
    store.set({ sound: false })
    expect(store.get().sound).toBe(false)
  })

  it('adopts changes made by another tab', () => {
    const storage = memory()
    const a = createSettingsStore(storage)
    const b = createSettingsStore(storage)
    const fn = vi.fn()
    a.subscribe(fn)
    b.set({ sound: false })
    a.reload()
    expect(a.get().sound).toBe(false)
    expect(fn).toHaveBeenCalledOnce()
    a.reload()
    expect(fn).toHaveBeenCalledOnce()
  })

  it('keeps a pending volume drag when another tab changes storage', () => {
    const storage = memory()
    const a = createSettingsStore(storage)
    a.set({ volume: 0.1 }, false)
    createSettingsStore(storage).set({ sound: false })
    a.reload()
    expect(a.get().volume).toBe(0.1)
    expect(a.get().sound).toBe(false)
    a.flush()
    expect(loadSettings(storage)).toMatchObject({ volume: 0.1, sound: false })
  })

  it('flush without pending changes writes nothing', () => {
    const storage = memory()
    createSettingsStore(storage).flush()
    expect(storage.getItem('skipbo.settings')).toBeNull()
  })

  it('syncs the shared store from window storage events', () => {
    localStorage.setItem('skipbo.settings', JSON.stringify({ sound: false }))
    window.dispatchEvent(new StorageEvent('storage', { key: 'other' }))
    expect(settingsStore.get().sound).toBe(true)
    window.dispatchEvent(
      new StorageEvent('storage', { key: 'skipbo.settings' }),
    )
    expect(settingsStore.get().sound).toBe(false)
  })

  it('defers persistence until flush when asked', () => {
    const storage = memory()
    const store = createSettingsStore(storage)
    store.set({ volume: 0.1 }, false)
    expect(store.get().volume).toBe(0.1)
    expect(loadSettings(storage).volume).toBe(defaultSettings.volume)
    store.flush()
    expect(loadSettings(storage).volume).toBe(0.1)
  })

  it('notifies subscribers', () => {
    const store = createSettingsStore(memory())
    const fn = vi.fn()
    store.subscribe(fn)
    store.set({ theme: 'light' })
    expect(fn).toHaveBeenCalledOnce()
  })
})

describe('settings panel', () => {
  it('persists a volume drag on release and on unmount, not on every tick', async () => {
    const user = userEvent.setup()
    const { unmount } = render(<SettingsButton />)
    await user.click(screen.getByRole('button', { name: 'Settings' }))
    const volume = screen.getByRole('slider', { name: 'Volume' })
    fireEvent.change(volume, { target: { value: '20' } })
    expect(settingsStore.get().volume).toBe(0.2)
    expect(localStorage.getItem('skipbo.settings')).toBeNull()
    fireEvent.pointerUp(volume)
    expect(loadSettings(localStorage).volume).toBe(0.2)
    fireEvent.change(volume, { target: { value: '30' } })
    unmount()
    expect(loadSettings(localStorage).volume).toBe(0.3)
  })

  it('closes on an outside click but not on a click inside', async () => {
    const user = userEvent.setup()
    render(<SettingsButton />)
    await user.click(screen.getByRole('button', { name: 'Settings' }))
    await user.click(screen.getByRole('heading', { name: 'Settings' }))
    expect(screen.getByRole('dialog')).toBeInTheDocument()
    await user.click(document.body)
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('toggles sound, which disables the volume slider', async () => {
    const user = userEvent.setup()
    render(<SettingsButton />)
    await user.click(screen.getByRole('button', { name: 'Settings' }))
    const volume = screen.getByRole('slider', { name: 'Volume' })
    expect(volume).toBeEnabled()
    await user.click(screen.getByRole('checkbox', { name: 'Sound' }))
    expect(settingsStore.get().sound).toBe(false)
    expect(volume).toBeDisabled()
  })

  it('sets reduce motion, offers no theme picker, and closes on Escape returning focus', async () => {
    const user = userEvent.setup()
    render(<SettingsButton />)
    const gear = screen.getByRole('button', { name: 'Settings' })
    await user.click(gear)
    expect(screen.queryByRole('combobox')).toBeNull()
    await user.click(screen.getByRole('checkbox', { name: 'Reduce motion' }))
    expect(settingsStore.get()).toMatchObject({
      theme: 'dark',
      reduceMotion: true,
    })
    await user.keyboard('{Escape}')
    expect(screen.queryByRole('dialog')).toBeNull()
    expect(gear).toHaveFocus()
  })
})

describe('soundFor', () => {
  const ev = (kind: string, seat = 0): GameEvent =>
    ({ type: 'event', kind, seat }) as GameEvent
  it('prefers a pile clear over a turn change over a plain card', () => {
    expect(soundFor([ev('card_played'), ev('pile_cleared')], 0)).toBe('clear')
    expect(soundFor([ev('card_played'), ev('turn_changed', 0)], 0)).toBe('turn')
    expect(soundFor([ev('card_played'), ev('turn_changed', 1)], 0)).toBe('card')
    expect(soundFor([ev('turn_changed', 1)], 0)).toBeNull()
  })
})
