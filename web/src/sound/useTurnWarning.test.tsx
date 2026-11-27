import { renderHook } from '@testing-library/react'
import { settingsStore } from '../settings/settings'
import * as sounds from './sounds'
import { useTurnWarning } from './useTurnWarning'

describe('useTurnWarning', () => {
  let play: ReturnType<typeof vi.spyOn>
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2026, 0, 1))
    play = vi.spyOn(sounds, 'playSound').mockImplementation(() => {})
    settingsStore.set({ sound: true, volume: 0.6 })
  })
  afterEach(() => {
    vi.useRealTimers()
    play.mockRestore()
  })

  it('plays once when ten seconds are left on your turn', () => {
    renderHook(() => useTurnWarning(Date.now() + 30_000, true))
    vi.advanceTimersByTime(19_000)
    expect(play).not.toHaveBeenCalled()
    vi.advanceTimersByTime(1_500)
    expect(play).toHaveBeenCalledTimes(1)
    expect(play).toHaveBeenCalledWith('warning', 0.6)
    vi.advanceTimersByTime(30_000)
    expect(play).toHaveBeenCalledTimes(1)
  })

  it('re-arms when a card restarts the clock', () => {
    const { rerender } = renderHook(({ at }) => useTurnWarning(at, true), {
      initialProps: { at: Date.now() + 30_000 },
    })
    vi.advanceTimersByTime(15_000)
    rerender({ at: Date.now() + 30_000 }) // a card was played: a fresh 30 s
    vi.advanceTimersByTime(19_000)
    expect(play).not.toHaveBeenCalled()
    vi.advanceTimersByTime(1_500)
    expect(play).toHaveBeenCalledTimes(1)
  })

  it('does not repeat for another snapshot of the same turn', () => {
    const end = Date.now() + 8_000
    const { rerender } = renderHook(({ at }) => useTurnWarning(at, true), {
      initialProps: { at: end },
    })
    expect(play).toHaveBeenCalledTimes(1)
    rerender({ at: end + 150 }) // a rejoin or someone's resume: same turn, small jitter
    expect(play).toHaveBeenCalledTimes(1)
  })

  it('plays at once when you join with under ten seconds left', () => {
    renderHook(() => useTurnWarning(Date.now() + 6_000, true))
    expect(play).toHaveBeenCalledTimes(1)
  })

  it('stays quiet for other players, without a timer, or with sound off', () => {
    renderHook(() => useTurnWarning(Date.now() + 5_000, false))
    renderHook(() => useTurnWarning(null, true))
    settingsStore.set({ sound: false })
    renderHook(() => useTurnWarning(Date.now() + 5_000, true))
    vi.advanceTimersByTime(60_000)
    expect(play).not.toHaveBeenCalled()
  })
})
