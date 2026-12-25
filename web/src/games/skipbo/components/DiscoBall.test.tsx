import { render } from '@testing-library/react'
import { DiscoBall } from './DiscoBall'
import { settingsStore } from '../../../settings/settings'

/** A 2D context that accepts every call and counts frames by clearRect. */
function fakeContext() {
  const gradient = { addColorStop: vi.fn() }
  const target = {
    clearRect: vi.fn(),
    createRadialGradient: vi.fn(() => gradient),
  }
  return new Proxy(target, {
    get: (t, k: string) => (k in t ? t[k as keyof typeof t] : vi.fn()),
    set: () => true,
  })
}

describe('DiscoBall', () => {
  let ctx: ReturnType<typeof fakeContext>
  let getContext: typeof HTMLCanvasElement.prototype.getContext

  beforeEach(() => {
    getContext = HTMLCanvasElement.prototype.getContext
    ctx = fakeContext()
    HTMLCanvasElement.prototype.getContext = (() =>
      ctx) as unknown as typeof getContext
  })
  afterEach(() => {
    HTMLCanvasElement.prototype.getContext = getContext
    settingsStore.set({ reduceMotion: false })
    vi.restoreAllMocks()
  })

  it('draws a single still frame when motion is reduced', () => {
    settingsStore.set({ reduceMotion: true })
    const raf = vi.spyOn(window, 'requestAnimationFrame')
    render(<DiscoBall />)
    expect(ctx.clearRect).toHaveBeenCalledTimes(1)
    expect(raf).not.toHaveBeenCalled()
  })

  it('animates and cancels the frame loop on unmount', () => {
    settingsStore.set({ reduceMotion: false })
    const raf = vi.spyOn(window, 'requestAnimationFrame').mockReturnValue(7)
    const cancel = vi.spyOn(window, 'cancelAnimationFrame')
    const { unmount } = render(<DiscoBall />)
    expect(raf).toHaveBeenCalled()
    unmount()
    expect(cancel).toHaveBeenCalledWith(7)
  })

  it('is hidden from assistive tech', () => {
    const { container } = render(<DiscoBall />)
    expect(container.firstElementChild).toHaveAttribute('aria-hidden', 'true')
  })
})
