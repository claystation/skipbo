import { act, render } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { Card } from './Card'
import { loadCardBacks, setCardBacksForTest } from './cardBacks'

afterEach(() => {
  setCardBacksForTest([])
  vi.restoreAllMocks()
})

const backs = (c: HTMLElement) => c.querySelectorAll('.sb-card--back-img')

describe('custom card backs', () => {
  it('keeps the built-in back when none are provided', () => {
    const { container } = render(<Card value={null} />)
    expect(container.querySelector('.sb-card--back')).not.toBeNull()
    expect(backs(container)).toHaveLength(0)
  })

  it('never decorates face-up cards', () => {
    setCardBacksForTest(['/card-backs/a.png'])
    const { container } = render(<Card value={5} />)
    expect(backs(container)).toHaveLength(0)
  })

  it('picks a random image per card back shown, not one for all', () => {
    setCardBacksForTest(['/card-backs/a.png', '/card-backs/b.png'])
    const rnd = vi.spyOn(Math, 'random')
    rnd.mockReturnValueOnce(0).mockReturnValueOnce(0.99)
    const { container } = render(
      <>
        <Card value={null} />
        <Card value={null} />
      </>,
    )
    const urls = [...backs(container)].map((e) =>
      (e as HTMLElement).style.getPropertyValue('--back-img'),
    )
    expect(urls).toEqual([
      'url("/card-backs/a.png")',
      'url("/card-backs/b.png")',
    ])
  })

  it('applies the list when it arrives after the card mounted', async () => {
    const fetcher = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ['my back.png'],
    }) as unknown as typeof fetch
    const { container } = render(<Card value={null} />)
    expect(backs(container)).toHaveLength(0)
    await act(() => loadCardBacks(fetcher))
    expect(backs(container)).toHaveLength(1)
    expect(
      (backs(container)[0] as HTMLElement).style.getPropertyValue('--back-img'),
    ).toBe('url("/card-backs/my%20back.png")')
  })

  it('retries after a failed load', async () => {
    const bad = vi
      .fn()
      .mockResolvedValue({ ok: false }) as unknown as typeof fetch
    await loadCardBacks(bad)
    const good = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ['a.png'],
    }) as unknown as typeof fetch
    const { container } = render(<Card value={null} />)
    await act(() => loadCardBacks(good))
    expect(backs(container)).toHaveLength(1)
  })
})
