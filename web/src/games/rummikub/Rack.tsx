import {
  useLayoutEffect,
  useRef,
  useState,
  type CSSProperties,
  type ReactNode,
} from 'react'
import type { TileId } from '../../protocol/types'
import { sortRack, type RackSort } from './rackSort'
import { Tile } from './Tile'

export interface RackProps {
  tiles: readonly TileId[]
  selected: readonly TileId[]
  /** Not your turn: tiles can be looked at and sorted, not picked up. */
  disabled?: boolean
  onToggle: (id: TileId) => void
  /** Put the picked-up tiles on the rack. */
  onSelectRack: () => void
  sort: RackSort
  onSort: (sort: RackSort) => void
  /** The turn's buttons: beside the rack, or under it on a phone. */
  actions?: ReactNode
}

const SORTS: readonly [RackSort, string][] = [
  ['runs', 'Runs'],
  ['groups', 'Groups'],
]

/**
 * The tiles that arrived since your last action. A tile the rack has held
 * before (taken back from the table) is not new.
 */
function useNewTiles(tiles: readonly TileId[]) {
  const [memory, setMemory] = useState(() => ({
    rack: tiles,
    seen: new Set(tiles),
    added: [] as TileId[],
  }))
  if (
    tiles.length !== memory.rack.length ||
    tiles.some((t, i) => t !== memory.rack[i])
  ) {
    const added = tiles.filter((t) => !memory.seen.has(t))
    const removed = memory.rack.some((t) => !tiles.includes(t))
    setMemory({
      rack: tiles,
      seen: new Set([...memory.seen, ...tiles]),
      added: added.length > 0 ? added : removed ? [] : memory.added,
    })
  }
  return {
    isNew: (id: TileId) => memory.added.includes(id),
    clear: () => setMemory((m) => ({ ...m, added: [] })),
  }
}

/**
 * Marks a rack wider than its ledge. Only then may a finger on a tile scroll it
 * sideways (`touch-action`), at the cost of dragging sideways.
 */
function useOverflow() {
  const ref = useRef<HTMLDivElement>(null)
  const measure = () => {
    const el = ref.current
    el?.classList.toggle('is-overflowing', el.scrollWidth > el.clientWidth)
  }
  useLayoutEffect(measure)
  useLayoutEffect(() => {
    if (!ref.current || typeof ResizeObserver === 'undefined') return
    const observer = new ResizeObserver(measure)
    observer.observe(ref.current)
    return () => observer.disconnect()
  }, [])
  return ref
}

export function Rack({
  tiles,
  selected,
  disabled,
  onToggle,
  onSelectRack,
  sort,
  onSort,
  actions,
}: RackProps) {
  const fresh = useNewTiles(tiles)
  const planks = useOverflow()
  const canPutBack = !disabled && selected.length > 0
  const putBack = () => {
    fresh.clear()
    onSelectRack()
  }
  // At most two rows: each holds at least half of the tiles.
  const half = Math.max(1, Math.ceil(tiles.length / 2))

  return (
    <div
      // A starting rack fits on one ledge, where a low screen needs the room.
      className={`rk-rack${tiles.length <= 14 ? ' rk-rack--few' : ''}`}
      data-testid="my-rack"
    >
      <div className="rk-rack__bar">
        <div className="rk-rack__sort" role="group" aria-label="Sort rack">
          {SORTS.map(([value, label]) => (
            <button
              key={value}
              type="button"
              className="sb-btn rk-rack__btn"
              aria-pressed={sort === value}
              onClick={() => onSort(value)}
            >
              {label}
            </button>
          ))}
        </div>
        {canPutBack && (
          <button
            type="button"
            className="sb-btn rk-rack__btn"
            onClick={putBack}
          >
            Put on rack
          </button>
        )}
      </div>
      <div className="rk-rack__main">
        <div className="rk-rack__stand">
          <div
            ref={planks}
            className="rk-rack__planks"
            data-target="rack"
            onClick={(e) => {
              const onTile = (e.target as Element).closest('.rk-tile')
              if (canPutBack && !onTile) putBack()
            }}
          >
            <div
              className="rk-rack__tiles"
              style={
                {
                  '--rk-half': half,
                  '--rk-count': Math.max(1, tiles.length),
                } as CSSProperties
              }
            >
              {sortRack(tiles, sort).map((id) => (
                <Tile
                  key={id}
                  id={id}
                  size="lg"
                  data-source="rack"
                  selected={selected.includes(id)}
                  isNew={fresh.isNew(id)}
                  disabled={disabled}
                  onClick={() => {
                    fresh.clear()
                    onToggle(id)
                  }}
                />
              ))}
            </div>
          </div>
        </div>
        {actions && <div className="rk-rack__actions">{actions}</div>}
      </div>
    </div>
  )
}
