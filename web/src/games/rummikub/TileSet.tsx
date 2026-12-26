import { Fragment, type HTMLAttributes, type ReactNode, type Ref } from 'react'
import { Icon } from '../../components/Icon'
import type { TileId } from '../../protocol/types'

export interface TileSetProps extends Omit<
  HTMLAttributes<HTMLDivElement>,
  'onSelect' | 'children'
> {
  tiles: readonly TileId[]
  /** Position on the table, from 0. */
  index: number
  state?: 'valid' | 'invalid' | 'neutral'
  /** Can take the picked-up tiles. */
  target?: boolean
  /** Offers the set as a destination: a button, plus its empty space. */
  onSelect?: () => void
  renderTile: (id: TileId, position: number) => ReactNode
  ref?: Ref<HTMLDivElement>
}

export function TileSet({
  tiles,
  index,
  state = 'neutral',
  target,
  onSelect,
  renderTile,
  className,
  onClick,
  ...rest
}: TileSetProps) {
  const classes = ['rk-set']
  if (state === 'invalid') classes.push('is-invalid')
  if (target) classes.push('is-target')
  if (onSelect) classes.push('is-selectable')
  if (className) classes.push(className)
  return (
    <div
      role="group"
      aria-label={`Set ${index + 1}`}
      data-set={index}
      data-valid={state === 'neutral' ? undefined : state === 'valid'}
      {...rest}
      className={classes.join(' ')}
      onClick={(e) => {
        onClick?.(e)
        // Tiles and the set's own button handle themselves.
        if (!(e.target as Element).closest('button')) onSelect?.()
      }}
    >
      {tiles.map((id, i) => (
        <Fragment key={id}>{renderTile(id, i)}</Fragment>
      ))}
      {state === 'invalid' && (
        <span className="rk-set__warning">
          <Icon name="alert" />
          Not a set yet
        </span>
      )}
      {onSelect && (
        <button
          type="button"
          className="rk-set__add"
          aria-label={`Add to set ${index + 1}`}
          onClick={onSelect}
        >
          <span aria-hidden="true">+</span>
        </button>
      )}
    </div>
  )
}
