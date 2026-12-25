import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import { vi } from 'vitest'
import { GameContext } from '../net/context'
import { fakeStore } from '../net/testing'
import game2p from '../protocol/fixtures/game-2p.json'
import lobby from '../protocol/fixtures/lobby.json'
import type { GameId, GameView, SkipboView, Room } from '../protocol/types'
import { GameScreen } from './GameScreen'
import { Lobby } from './Lobby'

// A game a newer server knows and this page does not.
const game = 'from_the_future' as GameId
const room: Room = { ...(lobby.room as Room), game }

describe('a game this page does not know', () => {
  it.each([
    ['lobby', <Lobby room={room} />, room, null],
    ['first deal', <GameScreen />, { ...room, phase: 'playing' }, null],
    [
      'table',
      <GameScreen />,
      { ...room, phase: 'playing' },
      { ...(game2p.view as SkipboView), game } as GameView,
    ],
    [
      'game over',
      <GameScreen />,
      { ...room, phase: 'finished' },
      { ...(game2p.view as SkipboView), game, winner: 0 } as GameView,
    ],
  ] as const)('asks for a reload instead of the %s', (_, ui, room, view) => {
    const { store } = fakeStore({ room, view })
    render(
      <MemoryRouter>
        <GameContext.Provider value={store}>{ui}</GameContext.Provider>
      </MemoryRouter>,
    )
    expect(screen.getByRole('status')).toHaveTextContent(
      'This game needs a newer version of the page',
    )
    expect(screen.getByRole('button', { name: 'Reload' })).toBeEnabled()
  })
})

describe('leaving a game this page does not know', () => {
  it('offers to leave the room, which asks the store to leave', async () => {
    const { store } = fakeStore({
      room: { ...(lobby.room as Room), game, phase: 'playing' },
    })
    const leave = vi.spyOn(store, 'leave')
    render(
      <MemoryRouter>
        <GameContext.Provider value={store}>
          <GameScreen />
        </GameContext.Provider>
      </MemoryRouter>,
    )
    await userEvent.click(screen.getByRole('button', { name: 'Leave room' }))
    expect(leave).toHaveBeenCalledOnce()
  })
})
