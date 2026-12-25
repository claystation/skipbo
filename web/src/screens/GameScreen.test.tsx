import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { GameContext } from '../net/context'
import { fakeStore } from '../net/testing'
import game2p from '../protocol/fixtures/game-2p.json'
import game3p from '../protocol/fixtures/game-3p.json'
import game4p from '../protocol/fixtures/game-4p.json'
import lobby from '../protocol/fixtures/lobby.json'
import type { SkipboView, Room } from '../protocol/types'
import { GameScreen } from './GameScreen'

function renderGame(view: SkipboView | null, n: number) {
  const base = lobby.room as Room
  const room: Room = {
    ...base,
    phase: 'playing',
    you: 0,
    players: Array.from({ length: n }, (_, seat) => ({
      seat,
      name: `P${seat + 1}`,
      connected: true,
      away: false,
      ready: false,
    })),
  }
  const { store } = fakeStore({ room, view })
  render(
    <MemoryRouter>
      <GameContext.Provider value={store}>
        <GameScreen />
      </GameContext.Provider>
    </MemoryRouter>,
  )
}

describe('GameScreen', () => {
  it('waits for the first snapshot', () => {
    renderGame(null, 2)
    expect(screen.getByRole('status')).toHaveTextContent('Dealing')
  })

  it.each([
    [2, game2p],
    [3, game3p],
    [4, game4p],
  ])('renders a live %ip game', (n, fixture) => {
    renderGame(fixture.view as SkipboView, n)
    expect(screen.getByRole('main')).toHaveClass(`sb-table--${n}p`)
    // One panel per opponent, four build piles, the hand and its discards.
    expect(screen.getAllByLabelText(/cards in stock/)).toHaveLength(n - 1)
    expect(screen.getByRole('group', { name: 'Your hand' })).toBeInTheDocument()
    expect(
      screen.getByRole('group', { name: 'Your discard piles' }),
    ).toBeInTheDocument()
  })
})
