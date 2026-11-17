import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { Card } from './Card'
import { Hand } from './Hand'
import { OpponentPanel } from './OpponentPanel'
import { BuildPile, StockPile } from './Piles'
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
    expect(screen.getByLabelText('Skip-Bo wild')).toBeInTheDocument()
    expect(screen.getByLabelText('Face-down card')).toBeInTheDocument()
  })

  it('is a button only when interactive', async () => {
    const onClick = vi.fn()
    render(<Card value={3} onClick={onClick} />)
    await userEvent.click(screen.getByRole('button', { name: 'Card 3' }))
    expect(onClick).toHaveBeenCalled()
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
    await userEvent.click(screen.getByRole('button', { name: 'Skip-Bo wild' }))
    expect(onSelect).toHaveBeenCalledWith(2)
  })
})

describe('piles', () => {
  it('shows an empty build pile without a card', () => {
    render(<BuildPile height={0} index={0} />)
    expect(screen.queryByLabelText(/^Card/)).not.toBeInTheDocument()
  })

  it('does not expose a target pile as a toggle', () => {
    render(<BuildPile height={3} index={1} onSelect={() => {}} />)
    expect(screen.getByRole('button')).not.toHaveAttribute('aria-pressed')
  })

  it('shows the stock top and count', () => {
    render(<StockPile count={26} top={9} />)
    expect(screen.getByLabelText('Card 9')).toBeInTheDocument()
    expect(screen.getByLabelText('26 cards')).toBeInTheDocument()
  })
})

describe('OpponentPanel', () => {
  it('shows disconnected status', () => {
    render(
      <OpponentPanel
        player={{ name: 'Bo', connected: false, away: false }}
        view={{
          stockCount: 30,
          stockTop: 5,
          handCount: 5,
          hand: null,
          discard: [[], [], [], []],
        }}
      />,
    )
    expect(screen.getByText('disconnected')).toBeInTheDocument()
  })
})

describe('TurnIndicator and Toast', () => {
  it('words the turn', () => {
    render(<TurnIndicator mine={false} name="Bo" />)
    expect(screen.getByRole('status')).toHaveTextContent("Bo's turn")
  })

  it('announces errors as alerts', () => {
    render(<Toast tone="error" message="Room full" />)
    expect(screen.getByRole('alert')).toHaveTextContent('Room full')
  })
})
