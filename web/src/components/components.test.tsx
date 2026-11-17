import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { Card } from './Card'
import { Hand } from './Hand'
import { OpponentPanel } from './OpponentPanel'
import { BuildPile, DiscardPile, DrawPile, StockPile } from './Pile'
import { Toast } from './Toast'
import { TurnIndicator } from './TurnIndicator'

describe('Card', () => {
  it('prints the value and labels wild and face-down cards', () => {
    render(
      <>
        <Card value={7} />
        <Card value={0} />
        <Card value={null} />
      </>,
    )
    expect(screen.getByLabelText('Card 7')).toHaveTextContent('7')
    expect(screen.getByLabelText('Skip-Bo')).toBeInTheDocument()
    expect(screen.getByLabelText('Face-down card')).toBeInTheDocument()
  })

  it('pairs each value group with its own class, never colour alone', () => {
    render(
      <>
        <Card value={2} />
        <Card value={6} />
        <Card value={11} />
      </>,
    )
    expect(screen.getByLabelText('Card 2')).toHaveClass('sb-card--g1')
    expect(screen.getByLabelText('Card 6')).toHaveClass('sb-card--g2')
    expect(screen.getByLabelText('Card 11')).toHaveClass('sb-card--g3')
  })

  it('is a button only when interactive', async () => {
    const onClick = vi.fn()
    render(<Card value={3} onClick={onClick} />)
    await userEvent.click(screen.getByRole('button', { name: 'Card 3' }))
    expect(onClick).toHaveBeenCalled()
  })

  it('does not fire clicks while disabled', async () => {
    const onClick = vi.fn()
    render(<Card value={3} disabled onClick={onClick} />)
    await userEvent.click(screen.getByRole('button', { name: 'Card 3' }))
    expect(onClick).not.toHaveBeenCalled()
  })

  it('marks selection on interactive and static cards', () => {
    render(
      <>
        <Card value={3} selected onClick={() => {}} />
        <Card value={4} selected />
      </>,
    )
    expect(screen.getByRole('button', { name: 'Card 3' })).toHaveAttribute(
      'aria-pressed',
      'true',
    )
    expect(screen.getByLabelText('Card 4')).toHaveClass('is-selected')
  })
})

describe('Hand', () => {
  it('reports the selected index and marks selection', async () => {
    const onSelect = vi.fn()
    render(<Hand cards={[1, 2, 0]} selected={1} onSelect={onSelect} />)
    expect(screen.getByRole('button', { name: 'Card 2' })).toHaveAttribute(
      'aria-pressed',
      'true',
    )
    await userEvent.click(screen.getByRole('button', { name: 'Skip-Bo' }))
    expect(onSelect).toHaveBeenCalledWith(2)
  })

  it('is inert while waiting', async () => {
    const onSelect = vi.fn()
    render(<Hand cards={[1]} waiting onSelect={onSelect} />)
    await userEvent.click(screen.getByRole('button', { name: 'Card 1' }))
    expect(onSelect).not.toHaveBeenCalled()
  })
})

describe('piles', () => {
  it('shows an empty build pile with its hint and no card value', () => {
    render(<BuildPile height={0} index={0} />)
    expect(
      screen.getByLabelText('Build pile 1, empty, needs 1 or Skip-Bo'),
    ).toBeInTheDocument()
    expect(screen.queryByLabelText(/^Card/)).not.toBeInTheDocument()
  })

  it('does not expose a build pile as a toggle', () => {
    render(<BuildPile height={3} index={1} onSelect={() => {}} />)
    expect(screen.getByRole('button')).not.toHaveAttribute('aria-pressed')
  })

  it('shows the stock top and count', () => {
    render(<StockPile count={26} top={9} />)
    expect(
      screen.getByLabelText(/top card 9, 26 cards left/),
    ).toBeInTheDocument()
    expect(screen.getByText('26')).toBeInTheDocument()
  })

  it('exposes selection on discard piles', () => {
    render(
      <DiscardPile cards={[7, 4]} index={0} selected onSelect={() => {}} />,
    )
    expect(screen.getByRole('button')).toHaveAttribute('aria-pressed', 'true')
  })

  it('shows the draw count', () => {
    render(<DrawPile count={82} />)
    expect(screen.getByText('82')).toBeInTheDocument()
  })
})

describe('OpponentPanel', () => {
  const view = {
    stockCount: 30,
    stockTop: 5,
    handCount: 5,
    hand: null,
    discard: [[], [], [], []],
  }

  it('shows disconnected status', () => {
    render(
      <OpponentPanel
        player={{ name: 'Bo', connected: false, away: false }}
        view={view}
        seat={1}
      />,
    )
    expect(screen.getAllByText('Disconnected').length).toBeGreaterThan(0)
  })

  it('shows away status when the server is playing', () => {
    render(
      <OpponentPanel
        player={{ name: 'Cy', connected: false, away: true }}
        view={view}
        seat={2}
      />,
    )
    expect(screen.getByText('Away · server plays')).toBeInTheDocument()
  })
})

describe('TurnIndicator and Toast', () => {
  it('words the turn', () => {
    render(<TurnIndicator mine={false} name="Bo" />)
    expect(screen.getByRole('status')).toHaveTextContent('Bo’s turn')
  })

  it('announces errors as alerts and can be dismissed', async () => {
    const onDismiss = vi.fn()
    render(
      <Toast
        tone="error"
        title="Illegal move"
        text="Room full"
        onDismiss={onDismiss}
      />,
    )
    expect(screen.getByRole('alert')).toHaveTextContent('Room full')
    await userEvent.click(screen.getByRole('button', { name: 'Dismiss' }))
    expect(onDismiss).toHaveBeenCalled()
  })
})
