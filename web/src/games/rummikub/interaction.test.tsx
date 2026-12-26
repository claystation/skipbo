import { act, fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import { vi } from 'vitest'
import { GameContext } from '../../net/context'
import { initialState, type GameStore, type State } from '../../net/store'
import lobby from '../../protocol/fixtures/rummikub-lobby.json'
import game2p from '../../protocol/fixtures/rummikub-2p.json'
import type { Room, RummikubView, TileId } from '../../protocol/types'
import { GameScreen } from '../../screens/GameScreen'

// Ids: black 0-12, blue 13-25, orange 26-38, red 39-51.
const RUN = [39, 40, 41] // red 1-3
const RACK = [42, 0, 13, 26, 12]

function table(patch: Partial<RummikubView> = {}, opened = true): RummikubView {
  const base = game2p.view as RummikubView
  return {
    ...base,
    you: 0,
    current: 0,
    winner: null,
    result: null,
    pool: 40,
    table: [[...RUN]],
    players: [
      { rackCount: RACK.length, rack: [...RACK], opened },
      { rackCount: 10, rack: null, opened: true },
    ],
    ...patch,
  }
}

function renderTable(view = table()) {
  const room: Room = {
    ...(lobby.room as Room),
    phase: 'playing',
    you: 0,
    players: ['Ada', 'Bo'].map((name, seat) => ({
      seat,
      name,
      connected: true,
      away: false,
      ready: false,
    })),
  }
  let state: State = { ...initialState, status: 'open', room, view }
  const listeners = new Set<() => void>()
  const set = (patch: Partial<State>) =>
    act(() => {
      state = { ...state, ...patch }
      listeners.forEach((l) => l())
    })
  let errors = 0
  const sent: unknown[] = []
  const store: GameStore = {
    getState: () => state,
    subscribe(l) {
      listeners.add(l)
      return () => listeners.delete(l)
    },
    connect() {},
    disconnect() {},
    send: (m) => void sent.push(m),
    leave() {},
    dismissError() {
      if (state.error) set({ error: null })
    },
  }
  render(
    <MemoryRouter>
      <GameContext.Provider value={store}>
        <GameScreen />
      </GameContext.Provider>
    </MemoryRouter>,
  )
  return {
    sent,
    /** A new game_state from the server. */
    snapshot: (v: RummikubView) => set({ view: v, seq: state.seq + 1 }),
    fail: (msg: string) =>
      set({ error: { id: ++errors, code: 'illegal_move', msg } }),
  }
}

const tile = (id: TileId) =>
  document.querySelector<HTMLElement>(`.rk-table [data-tile="${id}"]`)!
const setOf = (id: TileId) =>
  tile(id).closest('[data-set]')?.getAttribute('data-set') ?? null
const onRack = (id: TileId) => !!tile(id).closest('[data-testid="my-rack"]')
const button = (name: string | RegExp) => screen.getByRole('button', { name })
const click = (el: Element) => userEvent.click(el)

/** Drags the tile and lets go over `target`. */
function drag(id: TileId, target: () => Element | null) {
  document.elementFromPoint = vi.fn(() => target())
  const at = (clientX: number) => ({
    clientX,
    clientY: 0,
    button: 0,
    isPrimary: true,
  })
  fireEvent.pointerDown(tile(id), at(0))
  fireEvent.pointerMove(window, at(50))
  return () => fireEvent.pointerUp(window, at(50))
}
const zone = (name: string) => () =>
  document.querySelector(`[data-target="${name}"]`)

describe('tapping', () => {
  it('puts a rack tile in a set by tapping any tile of it', async () => {
    renderTable()
    await click(tile(42))
    expect(tile(42)).toHaveAccessibleName('red 4, selected')
    await click(tile(40))
    expect(setOf(42)).toBe('0')
    expect(screen.getByTestId('move-news')).toHaveTextContent(
      'red 4 added to set 1, valid',
    )
  })

  it('selects several tiles, starts a set and takes them back', async () => {
    renderTable()
    await click(tile(0))
    await click(tile(13))
    await click(tile(26))
    await click(button('New set'))
    expect([setOf(0), setOf(13), setOf(26)]).toEqual(['1', '1', '1'])
    await click(tile(13))
    await click(button('Put on rack'))
    expect(onRack(13)).toBe(true)
    expect(screen.getByTestId('move-news')).toHaveTextContent(
      'blue 1 is back on your rack',
    )
    expect(document.querySelector('[data-set="1"]')).toHaveAttribute(
      'data-valid',
      'false',
    )
  })

  it('toggles table tiles and lets go on Escape', async () => {
    renderTable()
    await click(tile(39))
    await click(tile(40))
    expect(tile(40)).toHaveAccessibleName('red 2, selected')
    await click(tile(40))
    expect(tile(40)).toHaveAccessibleName('red 2')
    fireEvent.keyDown(window, { key: 'Escape' })
    expect(tile(39)).toHaveAccessibleName('red 1')
  })

  it('leaves the table alone before the first play, and says why', async () => {
    renderTable(table({}, false))
    await click(tile(39))
    expect(tile(39)).toHaveAccessibleName('red 1')
    expect(screen.getByRole('alert')).toHaveTextContent('first play')
  })

  it('keeps the focus on a tile moved by keyboard', async () => {
    renderTable()
    tile(42).focus()
    await userEvent.keyboard('{Enter}')
    button('Add to set 1').focus()
    await userEvent.keyboard('{Enter}')
    expect(tile(42)).toHaveFocus()
  })
})

describe('dragging', () => {
  it('moves a tile to a set and back to the rack', () => {
    renderTable()
    drag(42, zone('set:0'))()
    expect(setOf(42)).toBe('0')
    drag(42, zone('rack'))()
    expect(onRack(42)).toBe(true)
  })

  it('takes the whole selection along and shows it', async () => {
    renderTable()
    await click(tile(0))
    await click(tile(13))
    const drop = drag(0, zone('new'))
    expect(document.querySelector('.rk-ghost')).toHaveTextContent('2')
    drop()
    expect([setOf(0), setOf(13)]).toEqual(['1', '1'])
    expect(document.querySelector('.rk-ghost')).toBeNull()
  })

  it('does nothing when dropped nowhere or cancelled', () => {
    renderTable()
    drag(42, () => null)()
    drag(42, zone('set:0'))
    fireEvent.pointerCancel(window)
    expect(onRack(42)).toBe(true)
  })
})

describe('undo, snapshots and sending', () => {
  async function addFour() {
    await click(tile(42))
    await click(button('Add to set 1'))
  }

  it('undoes one step and resets the turn', async () => {
    renderTable()
    await addFour()
    await click(tile(0))
    await click(button('New set'))
    await click(button('Undo'))
    expect([setOf(42), onRack(0)]).toEqual(['0', true])
    await click(button('Reset'))
    expect(onRack(42)).toBe(true)
    expect(button('Undo')).toHaveAttribute('aria-disabled', 'true')
  })

  it('keeps the draft on an equal snapshot and drops it on a new one', async () => {
    const { snapshot } = renderTable()
    await addFour()
    snapshot(table())
    expect(setOf(42)).toBe('0')
    snapshot(table({ table: [[...RUN], [1, 14, 27]] }))
    expect(onRack(42)).toBe(true)
  })

  it('sends the play once and blocks until the answer', async () => {
    const { sent, snapshot } = renderTable()
    await addFour()
    await click(button(/^Play/))
    fireEvent.click(button(/^Play/))
    fireEvent.click(button('Draw tile'))
    fireEvent.click(tile(0))
    drag(0, zone('new'))()
    expect(sent).toEqual([
      { type: 'move', move: { kind: 'play', sets: [[39, 40, 41, 42]] } },
    ])
    expect(tile(0)).toHaveAccessibleName('black 1')
    // Answered by a snapshot with the same content: free again.
    snapshot(table())
    await click(button(/^Play/))
    expect(sent).toHaveLength(2)
  })

  it('keeps the draft after an error and can send again', async () => {
    const { sent, fail } = renderTable()
    await addFour()
    await click(button(/^Play/))
    fail('that is not allowed')
    expect(setOf(42)).toBe('0')
    expect(screen.getByRole('alert')).toHaveTextContent('That is not allowed.')
    await click(button(/^Play/))
    expect(sent).toHaveLength(2)
  })

  it('drops the refusal once the draft changes, and still sends only once', async () => {
    const { sent, fail } = renderTable()
    await addFour()
    await click(button(/^Play/))
    fail('that is not allowed')
    await click(button('Undo'))
    expect(screen.queryByRole('alert')).toBeNull()

    await addFour()
    await click(button(/^Play/))
    fail('that is not allowed')
    await click(button('Draw tile'))
    await click(button(/put your tiles back/))
    await click(button('Draw tile'))
    expect(sent).toHaveLength(3)
  })

  it('sends nothing out of turn', () => {
    const { sent } = renderTable(table({ current: 1 }))
    fireEvent.click(button('Play'))
    fireEvent.click(button('Draw tile'))
    fireEvent.click(tile(42))
    drag(42, zone('set:0'))()
    expect(sent).toEqual([])
    expect(onRack(42)).toBe(true)
  })

  it('shows why a play cannot be sent', async () => {
    const { sent } = renderTable()
    await click(button('Play'))
    expect(screen.getByRole('alert')).toHaveTextContent('at least one tile')
    await click(tile(0))
    await click(button('New set'))
    await click(button(/^Play/))
    expect(screen.getByRole('alert')).toHaveTextContent('valid group or run')
    expect(sent).toEqual([])
  })

  it('warns about too few opening points but still sends', async () => {
    const view = table({ table: [] }, false)
    view.players[0].rack = [0, 13, 26]
    const { sent } = renderTable(view)
    for (const id of [0, 13, 26]) await click(tile(id))
    await click(button('New set'))
    expect(button(/^Play/)).toHaveAccessibleName('Play 3 3 of 30 points')
    await click(button(/^Play/))
    expect(sent).toHaveLength(1)
  })

  it('asks for a second tap before putting placed tiles back', async () => {
    const { sent } = renderTable()
    await addFour()
    await click(button('Draw tile'))
    expect(sent).toEqual([])
    await click(button('Draw and put your tiles back?'))
    expect(sent).toEqual([{ type: 'move', move: { kind: 'draw' } }])
    expect(onRack(42)).toBe(true)
  })

  it('forgets the question after another action or a while', async () => {
    renderTable()
    await addFour()
    await click(button('Draw tile'))
    await click(tile(0))
    expect(button('Draw tile')).toBeVisible()
    vi.useFakeTimers()
    fireEvent.click(button('Draw tile'))
    act(() => void vi.advanceTimersByTime(5000))
    expect(button('Draw tile')).toBeVisible()
    vi.useRealTimers()
  })

  it('passes instead of drawing when the pool is empty', async () => {
    const { sent } = renderTable(table({ pool: 0 }))
    await click(button('Pass turn'))
    expect(sent).toEqual([{ type: 'move', move: { kind: 'pass' } }])
  })
})
