import {
  act,
  fireEvent,
  render,
  renderHook,
  screen,
} from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import { vi } from 'vitest'
import { GameScreen } from '../../../screens/GameScreen'
import { GameContext } from '../../../net/context'
import { fakeStore } from '../../../net/testing'
import game2p from '../../../protocol/fixtures/game-2p.json'
import lobby from '../../../protocol/fixtures/lobby.json'
import type { SkipboView, Room } from '../../../protocol/types'
import { canPlay, parseSelection, parseTarget, resolveMove } from './moves'
import { useTableControls } from './useTableControls'

// Seat 0's turn, hand [3, 7, 0, 12, 5] over build piles of height [0, 2, 5, 11].
function table(patch: Partial<SkipboView> = {}) {
  const base = game2p.view as SkipboView
  const me = { ...base.players[0], hand: [3, 7, 0, 12, 5], handCount: 5 }
  const view: SkipboView = {
    ...base,
    you: 0,
    current: 0,
    winner: null,
    build: [0, 2, 5, 11],
    players: [me, ...base.players.slice(1)],
    ...patch,
  }
  return view
}

function renderTable(view: SkipboView) {
  const room: Room = {
    ...(lobby.room as Room),
    phase: 'playing',
    you: 0,
    players: view.players.map((_, seat) => ({
      seat,
      name: `P${seat + 1}`,
      connected: true,
      away: false,
      ready: false,
    })),
  }
  const { store, sent } = fakeStore({ room, view })
  render(
    <MemoryRouter>
      <GameContext.Provider value={store}>
        <GameScreen />
      </GameContext.Provider>
    </MemoryRouter>,
  )
  return sent
}

describe('rules hint', () => {
  it('accepts the next number or a wild', () => {
    expect(canPlay(1, 0)).toBe(true)
    expect(canPlay(3, 2)).toBe(true)
    expect(canPlay(0, 9)).toBe(true)
    expect(canPlay(5, 2)).toBe(false)
  })

  it('resolves plays, discards and refusals', () => {
    const v = table()
    expect(
      resolveMove(v, { kind: 'hand', index: 0 }, { kind: 'build', index: 1 }),
    ).toEqual({
      send: {
        type: 'move',
        move: { kind: 'play', from: { kind: 'hand', index: 0 }, to: 1 },
      },
    })
    expect(
      resolveMove(v, { kind: 'hand', index: 1 }, { kind: 'build', index: 1 }),
    ).toHaveProperty('notice')
    expect(
      resolveMove(v, { kind: 'hand', index: 3 }, { kind: 'discard', index: 2 }),
    ).toEqual({
      send: {
        type: 'move',
        move: { kind: 'discard', handIndex: 3, pile: 2 },
      },
    })
    expect(
      resolveMove(v, { kind: 'stock' }, { kind: 'discard', index: 0 }),
    ).toHaveProperty('notice')
  })

  it('round-trips DOM ids', () => {
    expect(parseSelection('hand:3')).toEqual({ kind: 'hand', index: 3 })
    expect(parseSelection('stock')).toEqual({ kind: 'stock' })
    expect(parseSelection('build:1')).toBeNull()
    expect(parseTarget('build:2')).toEqual({ kind: 'build', index: 2 })
    expect(parseTarget('nope')).toBeNull()
  })
})

describe('click to play', () => {
  it('selects a card, highlights legal piles and plays', async () => {
    const sent = renderTable(table())
    await userEvent.click(screen.getByRole('button', { name: 'Card 3' }))
    expect(screen.getByRole('button', { name: 'Card 3' })).toHaveAttribute(
      'aria-pressed',
      'true',
    )
    expect(screen.getByText('Play here')).toBeInTheDocument() // only pile 2 (height 2) takes a 3
    await userEvent.click(screen.getByRole('button', { name: /Build pile 2/ }))
    expect(sent).toEqual([
      {
        type: 'move',
        move: { kind: 'play', from: { kind: 'hand', index: 0 }, to: 1 },
      },
    ])
  })

  it('ignores further moves until the server has answered the first', async () => {
    const sent = renderTable(table())
    await userEvent.click(screen.getByRole('button', { name: 'Card 3' }))
    await userEvent.click(screen.getByRole('button', { name: /Build pile 2/ }))
    // The snapshot has not changed yet, so hand indexes may be stale.
    await userEvent.click(screen.getByRole('button', { name: 'Card 5' }))
    expect(screen.getByRole('button', { name: 'Card 5' })).toHaveAttribute(
      'aria-pressed',
      'false',
    )
    expect(sent).toHaveLength(1)
  })

  it('explains a move the rules do not allow instead of sending it', async () => {
    const sent = renderTable(table())
    await userEvent.click(screen.getByRole('button', { name: 'Card 7' }))
    await userEvent.click(screen.getByRole('button', { name: /Build pile 1/ }))
    expect(sent).toEqual([])
    expect(screen.getByRole('alert')).toHaveTextContent(/needs 1 or a Skip-Bo/)
  })

  it('discards a hand card on an own discard pile', async () => {
    const sent = renderTable(table())
    await userEvent.click(screen.getByRole('button', { name: 'Card 12' }))
    await userEvent.click(
      screen.getByRole('button', { name: /Your discard pile 3/ }),
    )
    expect(sent).toEqual([
      { type: 'move', move: { kind: 'discard', handIndex: 3, pile: 2 } },
    ])
  })

  it('deselects with Escape and by clicking again', async () => {
    renderTable(table())
    const card = () => screen.getByRole('button', { name: 'Card 3' })
    await userEvent.click(card())
    await userEvent.keyboard('{Escape}')
    expect(card()).toHaveAttribute('aria-pressed', 'false')
    await userEvent.click(card())
    await userEvent.click(card())
    expect(card()).toHaveAttribute('aria-pressed', 'false')
  })

  it('is inert on the opponent’s turn', () => {
    renderTable(table({ current: 1 }))
    expect(screen.queryByRole('button', { name: /Build pile/ })).toBeNull()
    expect(screen.queryByRole('button', { name: 'Card 3' })).toBeNull()
    expect(screen.getByRole('img', { name: 'Card 3' })).toBeInTheDocument()
  })

  it('offers to pass with an empty hand', async () => {
    const v = table()
    v.players[0] = { ...v.players[0], hand: [], handCount: 0 }
    const sent = renderTable(v)
    await userEvent.click(screen.getByRole('button', { name: 'Pass turn' }))
    expect(sent).toEqual([{ type: 'move', move: { kind: 'pass' } }])
  })
})

describe('after the server refuses a move', () => {
  function controls(errorId?: number) {
    const view = table()
    const send = vi.fn()
    const { result, rerender } = renderHook(
      (id: number | undefined) => useTableControls(view, send, id),
      { initialProps: errorId },
    )
    const play = () => {
      act(() => result.current.select({ kind: 'hand', index: 0 }))
      act(() => result.current.drop({ kind: 'build', index: 1 }))
    }
    return { send, rerender, play, pass: () => act(result.current.pass) }
  }

  it('accepts a new move once the refusal is dismissed', () => {
    const { send, rerender, play, pass } = controls()
    play()
    rerender(1)
    rerender(undefined)
    play()
    expect(send).toHaveBeenCalledTimes(2)
    rerender(2)
    rerender(undefined)
    pass()
    expect(send).toHaveBeenCalledTimes(3)
  })

  it('does not take dismissing an older refusal for an answer', () => {
    const { send, rerender, play, pass } = controls(1)
    play()
    rerender(undefined)
    play()
    pass()
    expect(send).toHaveBeenCalledTimes(1)
  })
})

describe('drag to play', () => {
  it('drops a hand card on a build pile', () => {
    const sent = renderTable(table())
    const pile = screen.getByRole('img', { name: /Build pile 2/ })
    document.elementFromPoint = vi.fn(() => pile)
    const card = screen.getByRole('button', { name: 'Card 3' })
    fireEvent.pointerDown(card, { button: 0, clientX: 10, clientY: 10 })
    fireEvent.pointerMove(window, { clientX: 60, clientY: 60 })
    expect(document.querySelector('.sb-ghost')).not.toBeNull()
    expect(card.hasAttribute('data-dragging')).toBe(true)
    fireEvent.pointerUp(window, { clientX: 60, clientY: 60 })
    expect(sent).toEqual([
      {
        type: 'move',
        move: { kind: 'play', from: { kind: 'hand', index: 0 }, to: 1 },
      },
    ])
    expect(document.querySelector('.sb-ghost')).toBeNull()
    expect(card.hasAttribute('data-dragging')).toBe(false)
  })

  it('treats a tiny movement as a click, and a drop on nothing as a cancel', () => {
    const sent = renderTable(table())
    document.elementFromPoint = vi.fn(() => document.body)
    const card = screen.getByRole('button', { name: 'Card 3' })
    fireEvent.pointerDown(card, { button: 0, clientX: 10, clientY: 10 })
    fireEvent.pointerMove(window, { clientX: 12, clientY: 11 })
    fireEvent.pointerUp(window, { clientX: 12, clientY: 11 })
    fireEvent.pointerDown(card, { button: 0, clientX: 10, clientY: 10 })
    fireEvent.pointerMove(window, { clientX: 90, clientY: 90 })
    fireEvent.pointerUp(window, { clientX: 90, clientY: 90 })
    expect(sent).toEqual([])
  })
})
