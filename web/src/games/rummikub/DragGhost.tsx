import { Tile } from './Tile'
import type { Drag } from './useRummikubControls'

/** The dragged tiles, following the pointer. Purely visual. */
export function DragGhost({ drag }: { drag: Drag }) {
  return (
    <div
      className="rk-ghost"
      aria-hidden="true"
      style={{ translate: `${drag.x}px ${drag.y}px` }}
    >
      {drag.tiles.slice(0, 4).map((id) => (
        // Not a second tile with this id for scripts and focus to find.
        <Tile key={id} id={id} {...{ 'data-tile': undefined }} />
      ))}
      {drag.tiles.length > 1 && (
        <b className="rk-ghost__count">{drag.tiles.length}</b>
      )}
    </div>
  )
}
