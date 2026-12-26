import { useLayoutEffect, useRef, type ReactNode } from 'react'
import type { TileId } from '../../protocol/types'
import type { Target } from './draft'
import { Tile } from './Tile'
import { TileSet, type TileSetProps } from './TileSet'

export type SetState = NonNullable<TileSetProps['state']>

export interface BoardProps {
  sets: readonly (readonly TileId[])[]
  selected?: readonly TileId[]
  /** Tiles placed this turn. */
  fresh?: ReadonlySet<TileId>
  /** Per set, by position; a missing entry is neutral. */
  setStates?: readonly SetState[]
  /** The sets that can take the picked-up tiles. */
  targets?: readonly number[]
  /** Picks a tile up or puts it down; without it the board is a picture. */
  onToggle?: (id: TileId) => void
  /** Moves the picked-up tiles; offered only while something is picked up. */
  onMove?: (to: Target) => void
  /** Shown under the sets. */
  actions?: ReactNode
}

/**
 * Makes the tiles one size smaller when the sets do not fit. It measures with
 * the normal size first, so the board grows back when there is room again.
 */
function useDense() {
  const ref = useRef<HTMLDivElement>(null)
  const fit = () => {
    const el = ref.current
    if (!el) return
    el.classList.remove('is-dense')
    el.classList.toggle('is-dense', el.scrollHeight > el.clientHeight)
  }
  useLayoutEffect(fit)
  useLayoutEffect(() => {
    if (!ref.current || typeof ResizeObserver === 'undefined') return
    const observer = new ResizeObserver(fit)
    observer.observe(ref.current)
    return () => observer.disconnect()
  }, [])
  return ref
}

/** Every set on the table, wrapping, in its own scroll area. */
export function Board({
  sets,
  selected = [],
  fresh,
  setStates,
  targets,
  onToggle,
  onMove,
  actions,
}: BoardProps) {
  const ref = useDense()
  const move = selected.length > 0 ? onMove : undefined
  return (
    <section className="rk-board" aria-label="Sets on the table">
      {/* Focusable, so a keyboard can scroll it. */}
      <div className="rk-board__scroll" ref={ref} tabIndex={0}>
        {sets.length === 0 && !move && (
          <p className="rk-board__empty">
            The table is still empty. The first set starts the party.
          </p>
        )}
        <div className="rk-board__sets">
          {sets.map((tiles, i) => (
            <TileSet
              key={i}
              index={i}
              tiles={tiles}
              state={setStates?.[i]}
              target={targets?.includes(i)}
              onSelect={move && (() => move({ kind: 'set', index: i }))}
              data-target={`set:${i}`}
              renderTile={(id) => (
                <Tile
                  id={id}
                  data-source={`set:${i}`}
                  selected={selected.includes(id)}
                  fresh={fresh?.has(id)}
                  onClick={onToggle && (() => onToggle(id))}
                />
              )}
            />
          ))}
          {move && (
            <button
              type="button"
              className="rk-board__new"
              data-target="new"
              onClick={() => move({ kind: 'new' })}
            >
              <span aria-hidden="true">+</span> New set
            </button>
          )}
        </div>
      </div>
      {actions}
    </section>
  )
}
