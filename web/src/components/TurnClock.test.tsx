import { act, render, screen } from '@testing-library/react'
import { TurnClock } from './TurnClock'

describe('TurnClock', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date(2026, 0, 1))
  })
  afterEach(() => vi.useRealTimers())

  it('renders nothing without a timer', () => {
    const { container } = render(<TurnClock endsAt={null} mine />)
    expect(container).toBeEmptyDOMElement()
  })

  it('counts down and warns the player on the clock once, in the last ten seconds', () => {
    render(<TurnClock endsAt={Date.now() + 12_000} mine />)
    expect(screen.getByRole('timer')).toHaveTextContent('0:12')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    act(() => void vi.advanceTimersByTime(2_000))
    expect(screen.getByRole('timer')).toHaveTextContent('0:10')
    expect(screen.getByRole('alert')).toHaveTextContent('10 seconds left')
    act(() => void vi.advanceTimersByTime(9_000))
    expect(screen.getByRole('timer')).toHaveTextContent('0:01')
    act(() => void vi.advanceTimersByTime(5_000))
    expect(screen.queryByRole('timer')).not.toBeInTheDocument()
  })

  it('disappears at 0:00 instead of freezing there', () => {
    render(<TurnClock endsAt={Date.now() + 1_000} mine />)
    expect(screen.getByRole('timer')).toHaveTextContent('0:01')
    act(() => void vi.advanceTimersByTime(1_500))
    expect(screen.queryByRole('timer')).not.toBeInTheDocument()
  })

  it("does not announce someone else's clock", () => {
    render(<TurnClock endsAt={Date.now() + 5_000} mine={false} />)
    expect(screen.getByRole('timer')).toHaveTextContent('0:05')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })
})
