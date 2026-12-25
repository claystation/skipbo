import { fireEvent, render, screen, within } from '@testing-library/react'
import { fixtures } from '../../../protocol/fixtures'
import type { SkipboView } from '../../../protocol/types'
import { GameTable } from './GameTable'

function view(key: string): SkipboView {
  const msg = fixtures[key]
  if (msg.type !== 'game_state') throw new Error(`${key} is not game_state`)
  return msg.view as SkipboView
}

const players = ['Ada', 'Bo', 'Cy', 'Dee'].map((name) => ({
  name,
  connected: true,
  away: false,
}))

describe('GameTable', () => {
  it('seats every opponent of a 4-player game and announces whose turn it is', () => {
    render(<GameTable view={view('game4p')} players={players} code="K7QWM" />)
    for (const name of ['Bo', 'Cy', 'Dee']) {
      expect(
        screen.getByRole('region', { name: new RegExp(`^${name},`) }),
      ).toBeInTheDocument()
    }
    expect(screen.getByRole('status')).toHaveTextContent('Bo’s turn')
    expect(screen.getByText('K7QWM')).toBeInTheDocument()
  })

  it('badges a non-classic ruleset and says nothing for the classic one', () => {
    const { rerender } = render(
      <GameTable
        view={view('game2p')}
        players={players}
        code="K7QWM"
        rules={{ stock: 'quick', timer: 'off' }}
      />,
    )
    expect(screen.getByText('Quick')).toBeInTheDocument()
    rerender(
      <GameTable
        view={view('game2p')}
        players={players}
        code="K7QWM"
        rules={{ stock: 'classic', timer: 'off' }}
      />,
    )
    expect(screen.queryByText('Quick')).not.toBeInTheDocument()
  })

  it('shows the clock, and lets an away player say they are back', () => {
    const onResume = vi.fn()
    const away = players.map((p, i) => (i === 0 ? { ...p, away: true } : p))
    render(
      <GameTable
        view={view('game2p')}
        players={away}
        code="K7QWM"
        turnEndsAt={Date.now() + 20_000}
        onResume={onResume}
      />,
    )
    expect(screen.getByRole('timer')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'I’m back' }))
    expect(onResume).toHaveBeenCalled()
  })

  it('shows the winner instead of a turn indicator when the game is over', () => {
    render(<GameTable view={view('gameOver')} players={players} code="K7QWM" />)
    expect(screen.getByText('Ada wins!')).toBeInTheDocument()
    expect(screen.queryByText(/’s turn/)).not.toBeInTheDocument()
  })

  it('falls back to placeholder names when a seat is missing', () => {
    render(<GameTable view={view('game3p')} players={[]} code="K7QWM" />)
    expect(
      screen.getByRole('region', { name: /^Player 2,/ }),
    ).toBeInTheDocument()
  })

  it('does not draw a count badge on a cleared stock pile', () => {
    render(<GameTable view={view('gameOver')} players={players} code="K7QWM" />)
    expect(screen.queryByText('0', { selector: '.sb-pile__badge' })).toBeNull()
  })

  it('opens a discard pile in full, bottom to top', () => {
    const v = structuredClone(view('game2p'))
    v.players[v.you].discard[0] = [3, 7, 0]
    render(<GameTable view={v} players={players} code="K7QWM" />)
    fireEvent.click(
      screen.getByRole('button', {
        name: /View all 3 cards in discard pile 1/,
      }),
    )
    const dialog = screen.getByRole('dialog', {
      name: 'Your discard pile 1',
    })
    const items = within(dialog).getAllByRole('listitem')
    expect(items).toHaveLength(3)
    expect(items[0]).toHaveTextContent('Bottom')
    expect(items[2]).toHaveTextContent('Top')
    fireEvent.keyDown(document.body, { key: 'Escape' })
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('closes the discard viewer when the game ends', () => {
    const v = structuredClone(view('game2p'))
    v.players[v.you].discard[0] = [3, 7]
    const { rerender } = render(
      <GameTable view={v} players={players} code="K7QWM" />,
    )
    fireEvent.click(screen.getByRole('button', { name: /View all 2 cards/ }))
    expect(screen.getByRole('dialog')).toBeInTheDocument()
    rerender(
      <GameTable view={{ ...v, winner: 1 }} players={players} code="K7QWM" />,
    )
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })
})
