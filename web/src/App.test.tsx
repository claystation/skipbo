import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, useLocation } from 'react-router-dom'
import { vi } from 'vitest'
import { App } from './App'
import { GameContext } from './net/context'
import { fakeStore } from './net/testing'
import { initialState, type GameStore, type State } from './net/store'
import lobbyFixture from './protocol/fixtures/lobby.json'
import type { Room } from './protocol/types'

const PLANET = 'Clays Spellen Planeet'
const SKIPBO = 'Clays SkipBo Paradijs'

/** Shows the router's current path, so a test can check where a click led. */
function Where() {
  return <p data-testid="where">{useLocation().pathname}</p>
}

function renderAt(path: string, patch?: Partial<State>) {
  const made = fakeStore({ status: 'open', ...patch })
  render(
    <GameContext.Provider value={made.store}>
      <MemoryRouter initialEntries={[path]}>
        <App />
        <Where />
      </MemoryRouter>
    </GameContext.Provider>,
  )
  return made
}

/** A store whose `leave` drops the seat, as the real one does, so screens change with it. */
function liveStore(patch: Partial<State>) {
  let state: State = { ...initialState, status: 'open', ...patch }
  const listeners = new Set<() => void>()
  const set = (p: Partial<State>) => {
    state = { ...state, ...p }
    listeners.forEach((l) => l())
  }
  const store: GameStore = {
    getState: () => state,
    subscribe: (l) => {
      listeners.add(l)
      return () => listeners.delete(l)
    },
    connect() {},
    disconnect() {},
    send() {},
    leave: vi.fn(() => set({ room: null, session: null, view: null })),
    dismissError() {},
  }
  return { store, set }
}

const room = lobbyFixture.room as Room
const seat = { code: room.code, token: 'tok', seat: room.you }

// The gallery is a lazy page with thousands of elements: loading and rendering
// it takes about a second, which is the default limit of findBy.
const PAGE_LOAD = { timeout: 4000 }

describe('App routes', () => {
  it('renders the home page with a card per listed game', () => {
    renderAt('/')
    expect(
      screen.getByRole('heading', { name: PLANET, level: 1 }),
    ).toBeInTheDocument()
    expect(
      screen.getByRole('link', { name: new RegExp(SKIPBO) }),
    ).toHaveAttribute('href', '/skipbo')
    expect(
      screen.getByRole('link', { name: /Clays Cijfer Polonaise/ }),
    ).toHaveAttribute('href', '/rummikub')
    expect(document.title).toBe(PLANET)
  })

  it('renders the game landing at /skipbo, with a link back to all games', () => {
    renderAt('/skipbo')
    expect(screen.getByRole('heading', { name: SKIPBO })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'All games' })).toHaveAttribute(
      'href',
      '/',
    )
    expect(document.title).toBe(SKIPBO)
    expect(screen.getByLabelText('Your nickname')).toBeInTheDocument()
  })

  it('prefills the join form on an invite link, without a create option', () => {
    renderAt('/r/xy7zz')
    expect(screen.getByLabelText(/Room code/)).toHaveValue('XY7ZZ')
    expect(
      screen.queryByRole('button', { name: 'Create room' }),
    ).not.toBeInTheDocument()
    expect(document.title).toBe(PLANET)
  })

  it.each(['/nope', '/constructor', '/toString', '/r'])(
    '%s goes to the home page',
    (path) => {
      renderAt(path)
      expect(screen.getByTestId('where')).toHaveTextContent(/^\/$/)
      expect(
        screen.getByRole('heading', { name: PLANET, level: 1 }),
      ).toBeInTheDocument()
    },
  )

  it('shows the lobby of a held seat on any path', () => {
    renderAt('/nope', { room, session: seat })
    expect(screen.getByRole('region', { name: 'Lobby' })).toBeInTheDocument()
    expect(document.title).toBe(SKIPBO)
  })

  it('shows Rejoining for a stored seat, with the planet title', () => {
    renderAt('/skipbo', { session: seat })
    expect(screen.getByRole('status')).toHaveTextContent('Rejoining')
    expect(document.title).toBe(PLANET)
  })

  it('leaves a room to the page of its game, even when joined by invite link', async () => {
    const { store } = liveStore({ room, session: seat })
    render(
      <GameContext.Provider value={store}>
        <MemoryRouter initialEntries={['/r/XY7ZZ']}>
          <App />
          <Where />
        </MemoryRouter>
      </GameContext.Provider>,
    )
    await userEvent.click(screen.getByRole('button', { name: 'Leave room' }))
    expect(store.leave).toHaveBeenCalledOnce()
    expect(screen.getByTestId('where')).toHaveTextContent('/skipbo')
    expect(
      screen.getByRole('heading', { name: SKIPBO, level: 1 }),
    ).toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: 'Create room' }),
    ).toBeInTheDocument()
  })

  it('a seat lost to an error stays on its path, with the error shown', () => {
    const { store, set } = liveStore({ room, session: seat })
    render(
      <GameContext.Provider value={store}>
        <MemoryRouter initialEntries={['/r/XY7ZZ']}>
          <App />
          <Where />
        </MemoryRouter>
      </GameContext.Provider>,
    )
    act(() =>
      set({
        room: null,
        session: null,
        error: { id: 1, code: 'bad_token', msg: 'raw' },
      }),
    )
    expect(screen.getByTestId('where')).toHaveTextContent('/r/XY7ZZ')
    expect(screen.getByRole('alert')).toHaveTextContent('Your seat is gone')
  })

  it('renders the gallery with every table state', async () => {
    renderAt('/dev/gallery')
    expect(
      await screen.findByRole('heading', { name: 'Dev gallery' }, PAGE_LOAD),
    ).toBeInTheDocument()
    for (const title of [
      'Home: 1 game',
      'Join: invite link with the code filled in',
      'Game landing: create a room or join one',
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
      await screen.findByRole('button', { name: /Theme: dark/ }, PAGE_LOAD),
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
