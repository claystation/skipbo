import { render, screen } from '@testing-library/react'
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

afterEach(() => settingsStore.set(defaultSettings))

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

  it('notifies subscribers', () => {
    const store = createSettingsStore(memory())
    const fn = vi.fn()
    store.subscribe(fn)
    store.set({ theme: 'light' })
    expect(fn).toHaveBeenCalledOnce()
  })
})

describe('settings panel', () => {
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

  it('sets theme and reduce motion, and closes on Escape returning focus', async () => {
    const user = userEvent.setup()
    render(<SettingsButton />)
    const gear = screen.getByRole('button', { name: 'Settings' })
    await user.click(gear)
    await user.selectOptions(screen.getByRole('combobox'), 'light')
    await user.click(screen.getByRole('checkbox', { name: 'Reduce motion' }))
    expect(settingsStore.get()).toMatchObject({
      theme: 'light',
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
