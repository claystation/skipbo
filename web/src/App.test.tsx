import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import { App } from './App'
import { GameContext } from './net/context'
import type { GameStore } from './net/store'
import { initialState } from './net/store'

const store: GameStore = {
  getState: () => initialState,
  subscribe: () => () => {},
  connect() {},
  disconnect() {},
  send() {},
  leave() {},
  dismissError() {},
}

function renderAt(path: string) {
  render(
    <GameContext.Provider value={store}>
      <MemoryRouter initialEntries={[path]}>
        <App />
      </MemoryRouter>
    </GameContext.Provider>,
  )
}

describe('App routes', () => {
  it('renders the landing screen', () => {
    renderAt('/')
    expect(screen.getByRole('heading', { name: 'Skip-Bo' })).toBeInTheDocument()
  })

  it('renders the gallery with every table state', async () => {
    renderAt('/dev/gallery')
    expect(
      await screen.findByRole('heading', { name: 'Dev gallery' }),
    ).toBeInTheDocument()
    for (const title of [
      'Table: 2 players',
      'Table: 3 players',
      'Table: 4 players',
      'Table: pile cleared',
      'Table: game over',
      'Table: disconnected players',
    ]) {
      expect(screen.getByRole('heading', { name: title })).toBeInTheDocument()
    }
  })

  it('switches theme and viewport', async () => {
    renderAt('/dev/gallery')
    await userEvent.click(
      await screen.findByRole('button', { name: /Theme: dark/ }),
    )
    expect(document.querySelector('.gallery')).toHaveAttribute(
      'data-theme',
      'light',
    )
    await userEvent.click(screen.getByRole('button', { name: /phone/ }))
    expect(screen.getByRole('button', { name: /phone/ })).toHaveAttribute(
      'aria-pressed',
      'true',
    )
  })
})
