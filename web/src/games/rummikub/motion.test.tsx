import { act, render, renderHook, screen } from '@testing-library/react'
import { vi } from 'vitest'
import type { GameEvent } from '../../net/store'
import type { RummikubView, TileId } from '../../protocol/types'
import { playCue } from '../../sound/sounds'
import { describeEvent } from './describe'
import { soundsFor } from './sounds'
import { TableMotion } from './TableMotion'
import { newTiles, useLastPlayed } from './tableDiff'

const ev = (e: Omit<GameEvent, 'type'>): GameEvent => ({ type: 'event', ...e })
const name = (s: number) => ['Ada', 'Bo'][s]

function view(
  table: TileId[][],
  current = 1,
  rack: TileId[] = [50],
): RummikubView {
  return {
    game: 'rummikub',
    you: 0,
    current,
    table,
    pool: 40,
    winner: null,
    result: null,
    players: [
      { rackCount: rack.length, rack, opened: true },
      { rackCount: 14, rack: null, opened: true },
    ],
  }
}

describe('describeEvent', () => {
  it('counts plays, names only your own drawn tile and words passes', () => {
    const say = (e: Omit<GameEvent, 'type'>, drawn?: TileId) =>
      describeEvent(ev(e), name, 0, drawn)
    expect(say({ kind: 'tiles_played', seat: 1, count: 4 })).toBe(
      'Bo played 4 tiles',
    )
    expect(say({ kind: 'tiles_played', seat: 0, count: 1 })).toBe(
      'You played 1 tile',
    )
    expect(say({ kind: 'tile_drawn', seat: 1 }, 45)).toBe('Bo drew a tile')
    expect(say({ kind: 'tile_drawn', seat: 0 }, 45)).toBe('You drew a red 7')
    expect(say({ kind: 'tile_drawn', seat: 0 }, 26)).toBe(
      'You drew an orange 1',
    )
    expect(say({ kind: 'tile_drawn', seat: 0 }, 104)).toBe('You drew a joker')
    expect(say({ kind: 'turn_passed', seat: 1 })).toBe('Bo passed')
    expect(say({ kind: 'turn_changed', seat: 0 })).toBe('Your turn')
  })
})

describe('table diff', () => {
  it('finds new tiles but not moved ones', () => {
    expect(
      newTiles(
        [[1, 2, 3]],
        [
          [1, 2],
          [3, 4, 5],
        ],
      ),
    ).toEqual([4, 5])
  })

  it('keeps what others played until the next turn ends', () => {
    const { result, rerender } = renderHook((v) => useLastPlayed(v), {
      initialProps: view([], 1),
    })
    expect(result.current.size).toBe(0)
    rerender(view([[1, 2, 3]], 0))
    expect([...result.current]).toEqual([1, 2, 3])
    rerender(view([[1, 2, 3]], 0)) // another snapshot of the same turn
    expect(result.current.size).toBe(3)
    rerender(view([[1, 2, 3, 4]], 1)) // your own play
    expect(result.current.size).toBe(0)
    rerender(view([[1, 2, 3, 4, 5]], 1)) // a winning play keeps the turn
    expect([...result.current]).toEqual([5])
  })
})

describe('sounds', () => {
  it('clicks at most five times and chimes after it for your turn', () => {
    expect(
      soundsFor(
        [
          ev({ kind: 'tiles_played', seat: 1, count: 14 }),
          ev({ kind: 'turn_changed', seat: 0 }),
        ],
        0,
      ),
    ).toEqual({ kind: 'wood', times: 5, then: 'turn' })
    expect(soundsFor([ev({ kind: 'tile_drawn', seat: 1 })], 0)).toEqual({
      kind: 'draw',
    })
    expect(soundsFor([ev({ kind: 'turn_changed', seat: 0 })], 0)).toEqual({
      kind: 'turn',
    })
    expect(soundsFor([ev({ kind: 'turn_passed', seat: 1 })], 0)).toBeNull()
    expect(() => playCue({ kind: 'wood', times: 5 }, 1)).not.toThrow()
  })
})

function Table({ v, events, seq }: Parameters<typeof scene>[0]) {
  return (
    <main>
      <span className="rk-pool__back" />
      <div data-seat="1" />
      <div className="rk-board__sets">
        {v.table.flat().map((id) => (
          <span key={id} data-tile={id} />
        ))}
      </div>
      <div data-testid="my-rack">
        {v.players[0].rack!.map((id) => (
          <span key={id} data-tile={id} />
        ))}
      </div>
      <TableMotion view={v} events={events} seq={seq} nameOf={name} />
    </main>
  )
}
function scene(p: { v: RummikubView; events: GameEvent[]; seq: number }) {
  return <Table {...p} />
}

describe('TableMotion', () => {
  const cancel = vi.fn()
  const animate = vi.fn<
    (frames: Keyframe[], options: KeyframeAnimationOptions) => object
  >(() => ({ cancel }))
  beforeEach(() => {
    vi.clearAllMocks()
    Element.prototype.animate = animate as never
  })
  afterEach(() => {
    delete (Element.prototype as { animate?: unknown }).animate
    delete (window as { matchMedia?: unknown }).matchMedia
  })

  const play = (tiles: TileId[]) => ({
    v: view([tiles], 0),
    events: [
      ev({ kind: 'tiles_played', seat: 1, count: tiles.length }),
      ev({ kind: 'turn_changed', seat: 0 }),
    ],
    seq: 2,
  })
  const fourteen = Array.from({ length: 14 }, (_, i) => i)

  it('hops in a play of 14 tiles within 1.5 seconds and cancels on unmount', () => {
    const { rerender, unmount, container } = render(
      scene({ v: view([]), events: [], seq: 1 }),
    )
    rerender(scene(play(fourteen)))
    expect(animate).toHaveBeenCalledTimes(14)
    const ends = animate.mock.calls.map(
      ([, o]) => Number(o.delay) + Number(o.duration),
    )
    expect(Math.max(...ends)).toBeLessThanOrEqual(1500)
    expect(container.querySelector('[data-tile][style]')).toBeNull()
    expect(screen.getByRole('log')).toHaveTextContent(
      'Bo played 14 tiles. Your turn',
    )
    unmount()
    expect(cancel).toHaveBeenCalledTimes(14)
  })

  it('does not hop tiles that were already in place', () => {
    const { rerender } = render(
      scene({ v: view([[1, 2, 3]]), events: [], seq: 1 }),
    )
    rerender(scene(play([1, 2, 3])))
    expect(animate).not.toHaveBeenCalled()
  })

  it('flies your drawn tile and names it, and an opponent’s face down', () => {
    const { rerender, container } = render(
      scene({ v: view([], 0), events: [], seq: 1 }),
    )
    rerender(
      scene({
        v: view([], 1, [50, 45]),
        events: [ev({ kind: 'tile_drawn', seat: 0 })],
        seq: 2,
      }),
    )
    expect(animate).toHaveBeenCalledTimes(1)
    expect(screen.getByRole('log')).toHaveTextContent('You drew a red 7')
    rerender(
      scene({
        v: view([], 0, [50, 45]),
        events: [ev({ kind: 'tile_drawn', seat: 1 })],
        seq: 3,
      }),
    )
    expect(animate).toHaveBeenCalledTimes(2)
    expect(container.querySelector('.rk-flight .rk-tile--back')).not.toBeNull()
  })

  it('says what the server did after a timeout', () => {
    render(
      scene({
        v: view([], 0),
        events: [
          ev({ kind: 'turn_timeout', seat: 1 }),
          ev({ kind: 'tile_drawn', seat: 1 }),
        ],
        seq: 1,
      }),
    )
    expect(screen.getByText('Bo ran out of time')).toBeInTheDocument()
    expect(screen.getByText('Bo drew a tile.')).toBeInTheDocument()
  })

  it('moves nothing under reduced motion', () => {
    window.matchMedia = vi.fn(() => ({
      matches: true,
      addEventListener: () => {},
      removeEventListener: () => {},
    })) as never
    const { rerender } = render(scene({ v: view([]), events: [], seq: 1 }))
    rerender(scene(play(fourteen)))
    expect(animate).not.toHaveBeenCalled()
  })
})

describe('a drawn tile in flight', () => {
  afterEach(() => {
    delete (Element.prototype as { animate?: unknown }).animate
  })

  it('is removed once it has landed', () => {
    const moves: { cancel: () => void; onfinish?: () => void }[] = []
    Element.prototype.animate = (() => {
      const move = { cancel: () => {} }
      moves.push(move)
      return move
    }) as never
    const { rerender, container } = render(
      scene({ v: view([]), events: [], seq: 1 }),
    )
    rerender(
      scene({
        v: view([], 0),
        events: [ev({ kind: 'tile_drawn', seat: 1 })],
        seq: 2,
      }),
    )
    expect(container.querySelector('.rk-flight')).not.toBeNull()
    act(() => moves.forEach((m) => m.onfinish?.()))
    expect(container.querySelector('.rk-flight')).toBeNull()
  })
})

describe('the your-turn toast', () => {
  const turn = ev({ kind: 'turn_changed', seat: 0 })
  const toast = (events: GameEvent[]) => {
    render(
      <TableMotion view={view([], 0)} events={events} seq={2} nameOf={name} />,
    )
    return screen.getByRole('status')
  }

  it('says what the player before you did', () => {
    const played = ev({ kind: 'tiles_played', seat: 1, count: 4 })
    expect(toast([played, turn])).toHaveTextContent('Bo played 4 tiles.')
  })

  it('leaves it to the timeout toast when time ran out', () => {
    const timedOut = ev({ kind: 'turn_timeout', seat: 1 })
    const drew = ev({ kind: 'tile_drawn', seat: 1 })
    expect(toast([timedOut, drew, turn])).toHaveTextContent(
      'Bo ran out of time',
    )
  })

  it('falls back to what you can do', () => {
    expect(toast([turn])).toHaveTextContent('or draw one')
  })
})
