import { fireEvent, render, screen } from '@testing-library/react'
import axe from 'axe-core'
import { Tile } from './Tile'
import { TileSet } from './TileSet'

async function violations(container: HTMLElement) {
  const res = await axe.run(container, {
    rules: { 'color-contrast': { enabled: false }, region: { enabled: false } },
  })
  return res.violations.map((v) => `${v.id}: ${v.nodes[0].html}`)
}

describe('Tile', () => {
  it('is an image named after the tile, with number and shape', () => {
    render(<Tile id={12} />)
    const tile = screen.getByRole('img', { name: 'black 13' })
    expect(tile).toHaveTextContent('13')
    expect(tile.querySelector('[data-shape="black"]')).toBeInTheDocument()
    expect(tile).toHaveAttribute('data-tile', '12')
  })

  it.each([
    [13, 'blue 1', 'blue'],
    [26, 'orange 1', 'orange'],
    [39, 'red 1', 'red'],
    [104, 'joker', 'joker'],
  ])('tile %i is %s', (id, name, shape) => {
    render(<Tile id={id} />)
    const tile = screen.getByRole('img', { name })
    expect(tile.querySelector(`[data-shape="${shape}"]`)).toBeInTheDocument()
  })

  it('shows the back without a tile id', () => {
    render(<Tile id={null} />)
    const back = screen.getByRole('img', { name: 'face-down tile' })
    expect(back).not.toHaveAttribute('data-tile')
  })

  it('names its states', () => {
    render(<Tile id={0} selected fresh isNew />)
    expect(
      screen.getByRole('img', {
        name: 'black 1, selected, just placed, new',
      }),
    ).toHaveClass('is-selected', 'is-fresh')
  })

  it('is a button with onClick and forwards props and ref', () => {
    const onClick = vi.fn()
    const onPointerDown = vi.fn()
    const ref = vi.fn()
    render(
      <Tile
        id={0}
        onClick={onClick}
        onPointerDown={onPointerDown}
        data-source="rack"
        style={{ opacity: 0.5 }}
        ref={ref}
      />,
    )
    const tile = screen.getByRole('button', { name: 'black 1' })
    fireEvent.pointerDown(tile)
    fireEvent.click(tile)
    expect(onClick).toHaveBeenCalledOnce()
    expect(onPointerDown).toHaveBeenCalledOnce()
    expect(ref).toHaveBeenCalledWith(tile)
    expect(tile).toHaveAttribute('data-source', 'rack')
    expect(tile).toHaveStyle({ opacity: '0.5' })
  })

  it('stays focusable but inert when disabled', () => {
    const onClick = vi.fn()
    render(<Tile id={0} onClick={onClick} disabled />)
    const tile = screen.getByRole('button')
    tile.focus()
    fireEvent.click(tile)
    expect(tile).toHaveFocus()
    expect(tile).toHaveAttribute('aria-disabled', 'true')
    expect(onClick).not.toHaveBeenCalled()
  })
})

describe('TileSet', () => {
  const set = (props: Partial<Parameters<typeof TileSet>[0]>) => (
    <TileSet
      tiles={[0, 1, 2]}
      index={1}
      renderTile={(id) => <Tile id={id} onClick={() => {}} />}
      {...props}
    />
  )

  it('carries the hooks and forwards data attributes', () => {
    render(set({ state: 'valid', ...{ 'data-target': 'set:1' } }))
    const group = screen.getByRole('group', { name: 'Set 2' })
    expect(group).toHaveAttribute('data-set', '1')
    expect(group).toHaveAttribute('data-valid', 'true')
    expect(group).toHaveAttribute('data-target', 'set:1')
    expect(screen.queryByText('Not a set yet')).not.toBeInTheDocument()
  })

  it('says when it is not a set, with an icon', () => {
    render(set({ state: 'invalid' }))
    expect(screen.getByRole('group')).toHaveAttribute('data-valid', 'false')
    expect(
      screen.getByText('Not a set yet').querySelector('svg'),
    ).toBeInTheDocument()
  })

  it('is selected by its button or empty space, not by a tile', () => {
    const onSelect = vi.fn()
    render(set({ onSelect, target: true }))
    const group = screen.getByRole('group')
    expect(group).toHaveClass('is-target')
    fireEvent.click(screen.getByRole('button', { name: 'black 1' }))
    expect(onSelect).not.toHaveBeenCalled()
    fireEvent.click(group)
    fireEvent.click(screen.getByRole('button', { name: 'Add to set 2' }))
    expect(onSelect).toHaveBeenCalledTimes(2)
  })

  it('has no axe violations', async () => {
    const { container } = render(
      <>
        {set({ state: 'invalid', onSelect: () => {}, target: true })}
        <Tile id={104} />
        <Tile id={null} />
        <Tile id={5} selected fresh onClick={() => {}} />
      </>,
    )
    expect(await violations(container)).toEqual([])
  })
})
