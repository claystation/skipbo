import { fireEvent, render, screen, within } from '@testing-library/react'
import blocked from '../../protocol/fixtures/rummikub-blocked.json'
import full from '../../protocol/fixtures/rummikub-full.json'
import over from '../../protocol/fixtures/rummikub-over.json'
import start from '../../protocol/fixtures/rummikub-start.json'
import game4p from '../../protocol/fixtures/rummikub-4p.json'
import type { RummikubView } from '../../protocol/types'
import { RummikubTable, type RummikubControls } from './RummikubTable'

const players = ['Ada', 'Bo', 'Cy', 'Dee'].map((name) => ({
  name,
  connected: true,
  away: false,
}))

function show(f: { view: unknown }, controls?: Partial<RummikubControls>) {
  const view = f.view as RummikubView
  return render(
    <RummikubTable
      view={view}
      players={players.slice(0, view.players.length)}
      code="K7QWM"
      controls={
        controls && {
          sets: view.table,
          rack: view.players[view.you].rack!,
          selected: [],
          disabled: false,
          onToggle: () => {},
          onMove: () => {},
          ...controls,
        }
      }
    />,
  )
}

const rackOf = (f: typeof game4p) => (f.view as RummikubView).players[0].rack!

describe('RummikubTable', () => {
  it('shows every set, the rack, the pool and the opponents', () => {
    const { container } = show(game4p)
    screen.getByRole('main', { name: 'Rummikub game table' })
    expect(container.querySelectorAll('[data-set]')).toHaveLength(5)
    expect(
      within(screen.getByTestId('my-rack')).getAllByRole('button', {
        name: /^(black|blue|orange|red|joker)/,
      }),
    ).toHaveLength(9)
    expect(container.querySelector('.rk-pool')).toHaveTextContent(
      '46in the pool',
    )
    expect(
      [...container.querySelectorAll('[data-seat]')].map((e) =>
        e.getAttribute('aria-label'),
      ),
    ).toEqual([
      'Bo, Connected, 16 tiles, not opened',
      'Cy, Connected, 7 tiles, opened',
      'Dee, Connected, 9 tiles, opened',
    ])
  })

  it('draws at most 14 little backs', () => {
    const { container } = show(game4p)
    expect(container.querySelectorAll('[data-seat="1"] i')).toHaveLength(14)
  })

  it('has a friendly line for an empty table and says whose turn it is', () => {
    show(start)
    screen.getByText(/the table is still empty/i)
    screen.getByText('Bo’s turn')
    expect(screen.getByTestId('my-area')).not.toHaveAttribute('data-my-turn')
  })

  it('marks your own turn', () => {
    show(full)
    screen.getByText('Play tiles from your rack, or draw one')
    expect(screen.getByTestId('my-area')).toHaveAttribute(
      'data-my-turn',
      'true',
    )
  })

  it.each([
    [over, 'You win!', 'You emptied the rack first.'],
    [blocked, 'Bo wins!', 'Nobody could play. Bo had the fewest points left.'],
  ])('says who won', (f, title, text) => {
    show(f)
    screen.getByText(title)
    screen.getByText(text)
    screen.getByTestId('my-rack')
    expect(screen.getByTestId('my-area')).not.toHaveAttribute('data-my-turn')
  })

  it('offers places for picked-up tiles', () => {
    const onMove = vi.fn()
    const { container } = show(game4p, {
      selected: [rackOf(game4p)[0]],
      onMove,
    })
    fireEvent.click(screen.getByRole('button', { name: 'New set' }))
    fireEvent.click(screen.getByRole('button', { name: 'Add to set 2' }))
    fireEvent.click(screen.getByRole('button', { name: 'Put on rack' }))
    expect(onMove.mock.calls).toEqual([
      [{ kind: 'new' }],
      [{ kind: 'set', index: 1 }],
      [{ kind: 'rack' }],
    ])
    for (const target of ['new', 'set:0', 'rack'])
      expect(
        container.querySelector(`[data-target="${target}"]`),
      ).toBeInTheDocument()
  })

  it.each([
    ['nothing is picked up', game4p, []],
    ['it is not your turn', start, [104]],
  ])('has no New set place when %s', (_, f, selected) => {
    show(f, { selected })
    expect(screen.queryByRole('button', { name: 'New set' })).toBeNull()
  })
})

describe('tiles to look at', () => {
  const view = (table: number[][], current: number): RummikubView => ({
    ...(game4p.view as RummikubView),
    table,
    current,
  })
  const table = (v: RummikubView, fresh?: ReadonlySet<number>) => (
    <RummikubTable
      view={v}
      players={players}
      code="K7QWM"
      controls={{
        sets: v.table,
        rack: [],
        selected: [],
        fresh,
        disabled: false,
        onToggle: () => {},
        onMove: () => {},
      }}
    />
  )
  const marked = (el: HTMLElement) =>
    [...el.querySelectorAll('.rk-board .is-fresh')].map((t) =>
      Number(t.getAttribute('data-tile')),
    )

  it('marks what the last player played, until you place a tile yourself', () => {
    const { rerender, container } = render(table(view([], 1)))
    const next = view([[1, 2, 3]], 0)
    rerender(table(next, new Set()))
    expect(marked(container)).toEqual([1, 2, 3])
    rerender(table(next, new Set([2])))
    expect(marked(container)).toEqual([2])
  })
})
