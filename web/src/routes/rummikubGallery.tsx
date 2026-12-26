import { Fragment, useState, type ReactNode } from 'react'
import { Rack } from '../games/rummikub/Rack'
import { RummikubTable } from '../games/rummikub/RummikubTable'
import { useRackSort } from '../games/rummikub/rackSort'
import { Tile, type TileSize } from '../games/rummikub/Tile'
import { TileSet, type TileSetProps } from '../games/rummikub/TileSet'
import { rummikubFixtures } from '../protocol/fixtures'
import type { RummikubView, TileId } from '../protocol/types'

const noop = () => {}
const sizes: TileSize[] = ['sm', 'md', 'lg']

function Specimen({
  size,
  ...set
}: Partial<TileSetProps> & { size: TileSize }) {
  return (
    <TileSet
      tiles={[13, 14, 15]}
      index={0}
      renderTile={(id) => <Tile id={id} size={size} onClick={noop} />}
      {...set}
    />
  )
}

export function RummikubSpecimens() {
  return (
    <div className="gallery__rk">
      {sizes.map((size) => (
        <div key={size}>
          <h3>Size {size}</h3>
          <div className="gallery__row">
            {[0, 25, 30, 51, 104, null].map((id) => (
              <Tile key={String(id)} id={id} size={size} />
            ))}
            <Tile id={12} size={size} selected onClick={noop} />
            <Tile id={104} size={size} selected onClick={noop} />
            <Tile id={40} size={size} fresh />
            <Tile id={41} size={size} isNew />
            <Tile id={42} size={size} disabled onClick={noop} />
          </div>
          <div className="gallery__row">
            <Specimen size={size} />
            <Specimen size={size} state="valid" index={1} />
            <Specimen
              size={size}
              state="valid"
              index={2}
              target
              onSelect={noop}
            />
            <Specimen size={size} state="invalid" index={3} tiles={[0, 27]} />
            <Specimen
              size={size}
              index={4}
              tiles={[26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38]}
            />
          </div>
        </div>
      ))}
    </div>
  )
}

const fourteen = [0, 1, 2, 17, 18, 26, 38, 40, 52, 60, 77, 90, 104, 105]
const thirty = [
  ...fourteen,
  ...[3, 4, 5, 6, 19, 20, 21, 30, 31, 44, 45, 46, 61, 62, 63, 64],
]

function DemoRack({
  tiles,
  disabled,
}: {
  tiles: TileId[]
  disabled?: boolean
}) {
  const [sort, setSort] = useRackSort()
  const [selected, setSelected] = useState<TileId[]>(disabled ? [] : [tiles[1]])
  return (
    <div>
      <h3>
        {tiles.length} tiles, {disabled ? 'waiting' : 'your turn'}
      </h3>
      <Rack
        tiles={tiles}
        selected={selected}
        disabled={disabled}
        sort={sort}
        onSort={setSort}
        onToggle={(id) =>
          setSelected((s) =>
            s.includes(id) ? s.filter((t) => t !== id) : [...s, id],
          )
        }
        onSelectRack={() => setSelected([])}
      />
    </div>
  )
}

export function RummikubRacks() {
  return (
    <div className="gallery__rk">
      {[fourteen.slice(0, 3), fourteen, thirty].map((tiles) => (
        <DemoRack key={tiles.length} tiles={tiles} />
      ))}
      <DemoRack tiles={fourteen} disabled />
    </div>
  )
}

const tableFixtures = [
  ['start', 'start, the table is empty'],
  ['2p', '2 players'],
  ['3p', '3 players'],
  ['4p', '4 players'],
  ['full', 'a full table'],
  ['over', 'game over'],
  ['blocked', 'game over, blocked'],
] as const

/** Every Rummikub game fixture, each on a stage of the gallery. */
export function RummikubTables({
  stage,
}: {
  stage: (title: string, table: ReactNode) => ReactNode
}) {
  return tableFixtures.map(([key, title]) => {
    const msg = rummikubFixtures[key]
    if (msg.type !== 'game_state') throw new Error(`${key} is not game_state`)
    const view = msg.view as RummikubView
    return (
      <Fragment key={key}>
        {stage(
          `Rummikub table: ${title}`,
          <RummikubTable
            view={view}
            players={['Ada', 'Bo', 'Cy', 'Dee']
              .slice(0, view.players.length)
              .map((name) => ({ name, connected: true, away: false }))}
            code="K7QWM"
          />,
        )}
      </Fragment>
    )
  })
}
