import { fireEvent, render, screen } from '@testing-library/react'
import axe from 'axe-core'
import { Rack, type RackProps } from './Rack'
import { sortRack, useRackSort } from './rackSort'

// black 3, blue 1, black 3 (second copy), red 1, black 1, two jokers
const tiles = [105, 2, 13, 54, 39, 0, 104]

describe('sortRack', () => {
  it('sorts runs by colour then number, jokers last', () => {
    expect(sortRack(tiles, 'runs')).toEqual([0, 2, 54, 13, 39, 104, 105])
  })

  it('sorts groups by number then colour, jokers last', () => {
    expect(sortRack(tiles, 'groups')).toEqual([0, 13, 39, 2, 54, 104, 105])
  })

  it('does not change its input', () => {
    const rack = [2, 0]
    sortRack(rack, 'runs')
    expect(rack).toEqual([2, 0])
  })
})

it('remembers the sort order for the session', () => {
  function Probe() {
    const [sort, setSort] = useRackSort()
    return <button onClick={() => setSort('groups')}>{sort}</button>
  }
  const first = render(<Probe />)
  fireEvent.click(screen.getByRole('button', { name: 'runs' }))
  first.unmount()
  render(<Probe />)
  expect(screen.getByRole('button')).toHaveTextContent('groups')
  sessionStorage.clear()
})

describe('Rack', () => {
  const props: RackProps = {
    tiles: [13, 0, 2],
    selected: [],
    onToggle: () => {},
    onSelectRack: () => {},
    sort: 'runs',
    onSort: () => {},
  }
  const names = () =>
    [...screen.getByTestId('my-rack').querySelectorAll('.rk-tile')].map((t) =>
      t.getAttribute('aria-label'),
    )

  it('renders in the sorted order with the hooks', () => {
    render(<Rack {...props} />)
    expect(names()).toEqual(['black 1', 'black 3', 'blue 1'])
    expect(screen.getByRole('button', { name: 'black 1' })).toHaveAttribute(
      'data-source',
      'rack',
    )
  })

  it('toggles tiles, shows the selection and offers the rack', () => {
    const onToggle = vi.fn()
    const onSelectRack = vi.fn()
    const { container } = render(
      <Rack
        {...props}
        selected={[0]}
        onToggle={onToggle}
        onSelectRack={onSelectRack}
      />,
    )
    fireEvent.click(screen.getByRole('button', { name: 'black 1, selected' }))
    expect(onToggle).toHaveBeenCalledWith(0)
    expect(onSelectRack).not.toHaveBeenCalled()
    fireEvent.click(container.querySelector('.rk-rack__tiles')!)
    fireEvent.click(screen.getByRole('button', { name: 'Put on rack' }))
    expect(onSelectRack).toHaveBeenCalledTimes(2)
  })

  it('reports the sort choice', () => {
    const onSort = vi.fn()
    render(<Rack {...props} onSort={onSort} />)
    expect(screen.getByRole('button', { name: 'Runs' })).toHaveAttribute(
      'aria-pressed',
      'true',
    )
    fireEvent.click(screen.getByRole('button', { name: 'Groups' }))
    expect(onSort).toHaveBeenCalledWith('groups')
  })

  it('does not pick up tiles while waiting', () => {
    const onToggle = vi.fn()
    render(<Rack {...props} disabled onToggle={onToggle} />)
    fireEvent.click(screen.getByRole('button', { name: 'black 1' }))
    expect(onToggle).not.toHaveBeenCalled()
  })

  it('marks a drawn tile as new until the next action', () => {
    const { rerender } = render(<Rack {...props} />)
    rerender(<Rack {...props} tiles={[13, 0, 2, 40]} />)
    expect(screen.getByRole('button', { name: 'red 2, new' })).toBeVisible()
    fireEvent.click(screen.getByRole('button', { name: 'black 1' }))
    expect(screen.getByRole('button', { name: 'red 2' })).toBeVisible()
  })

  it('does not call a tile taken back from the table new', () => {
    const { rerender } = render(<Rack {...props} />)
    rerender(<Rack {...props} tiles={[13, 0]} />)
    rerender(<Rack {...props} />)
    expect(names()).toEqual(['black 1', 'black 3', 'blue 1'])
  })

  it('has no axe violations', async () => {
    const { container } = render(<Rack {...props} selected={[0]} />)
    const res = await axe.run(container, {
      rules: {
        'color-contrast': { enabled: false },
        region: { enabled: false },
      },
    })
    expect(res.violations).toEqual([])
  })
})
