import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { vi } from 'vitest'
import { GameContext } from '../net/context'
import { fakeStore } from '../net/testing'
import gameOver from '../protocol/fixtures/game-over.json'
import lobby from '../protocol/fixtures/lobby.json'
import type { GameView, Room } from '../protocol/types'
import { GameOver } from './GameOver'
import { GameScreen } from './GameScreen'

const view = gameOver.view as GameView
const players = [{ name: 'Ada' }, { name: 'Bo' }, { name: 'Cy' }]

describe('GameOver', () => {
  it('announces the winner and lists final stock counts, closest first', () => {
    render(
      <GameOver
        view={view}
        players={players}
        onRematch={() => {}}
        onLeave={() => {}}
      />,
    )
    expect(screen.getByRole('status')).toHaveTextContent(
      `${players[view.winner!].name} wins!`,
    )
    const rows = screen.getAllByRole('listitem')
    expect(rows).toHaveLength(view.players.length)
    expect(rows[0]).toHaveTextContent(players[view.winner!].name)
    expect(rows[0]).toHaveTextContent('0')
  })

  it('says "You win!" to the winner', () => {
    render(
      <GameOver
        view={{ ...view, you: view.winner! }}
        players={players}
        onRematch={() => {}}
        onLeave={() => {}}
      />,
    )
    expect(screen.getByRole('status')).toHaveTextContent('You win!')
  })

  it('asks for a rematch or leaves', async () => {
    const onRematch = vi.fn()
    const onLeave = vi.fn()
    render(
      <GameOver
        view={view}
        players={players}
        onRematch={onRematch}
        onLeave={onLeave}
      />,
    )
    await userEvent.click(screen.getByRole('button', { name: 'Play again' }))
    await userEvent.click(screen.getByRole('button', { name: 'Leave room' }))
    expect(onRematch).toHaveBeenCalled()
    expect(onLeave).toHaveBeenCalled()
  })
})

describe('GameScreen at the end of a game', () => {
  it('shows the game over screen and sends rematch', async () => {
    const room: Room = { ...(lobby.room as Room), phase: 'finished' }
    const { store, sent } = fakeStore({ room, view })
    render(
      <GameContext.Provider value={store}>
        <GameScreen />
      </GameContext.Provider>,
    )
    await userEvent.click(screen.getByRole('button', { name: 'Play again' }))
    expect(sent).toEqual([{ type: 'rematch' }])
  })
})
