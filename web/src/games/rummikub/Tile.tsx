import type { ButtonHTMLAttributes, HTMLAttributes, Ref } from 'react'
import type { TileId } from '../../protocol/types'
import { colourOf, isJoker, tileName, valueOf, type TileColour } from './tiles'

export type TileSize = 'sm' | 'md' | 'lg'

export interface TileProps extends Omit<
  ButtonHTMLAttributes<HTMLButtonElement>,
  'id' | 'disabled' | 'onClick' | 'type' | 'children'
> {
  /** null shows the back. */
  id: TileId | null
  size?: TileSize
  /** Picked up. */
  selected?: boolean
  /** Placed this turn. */
  fresh?: boolean
  /** Just drawn into the rack. */
  isNew?: boolean
  /** Stays focusable, but cannot be pressed. */
  disabled?: boolean
  /** Makes the tile a button. */
  onClick?: () => void
  ref?: Ref<HTMLElement>
}

const SHAPES: Record<TileColour | 'joker', string> = {
  black: 'M1.5 1.5h9v9h-9z',
  blue: 'M6 1a5 5 0 1 0 0 10a5 5 0 1 0 0-10z',
  orange: 'M6 1l5.5 10h-11z',
  red: 'M6 0l5 6-5 6-5-6z',
  joker:
    'M6 0l1.6 4.2 4.4.2-3.4 2.8 1.2 4.4L6 9.1l-3.8 2.5 1.2-4.4L0 4.4l4.4-.2z',
}

function Shape({ name }: { name: keyof typeof SHAPES }) {
  return (
    <svg
      className="rk-tile__shape"
      data-shape={name}
      viewBox="0 0 12 12"
      aria-hidden="true"
    >
      <path d={SHAPES[name]} />
    </svg>
  )
}

/** A carnival mask with two feathers, deliberately without a face. */
function Mask() {
  return (
    <svg className="rk-tile__mask" viewBox="0 0 40 36" aria-hidden="true">
      <path className="rk-mask-1" d="M17 15C8 11 7 5 9 1c6 2 10 7 10 14z" />
      <path className="rk-mask-2" d="M23 15c9-4 10-10 8-14-6 2-10 7-10 14z" />
      <path
        className="rk-mask-1"
        d="M20 16C15 12 8 12 1 14c0 11 5 19 11 19 4 0 6-5 8-5z"
      />
      <path
        className="rk-mask-2"
        d="M20 16c5-4 12-4 19-2 0 11-5 19-11 19-4 0-6-5-8-5z"
      />
      <path
        className="rk-mask-hole"
        d="M6 21l6-3 5 4-6 3zM34 21l-6-3-5 4 6 3z"
      />
    </svg>
  )
}

/** Harlequin diamonds inside the cream border. */
function Back() {
  const diamonds = []
  for (let row = 0; row <= 8; row++) {
    for (let col = 0; col <= 4; col++) {
      if ((row + col) % 2 !== 0) continue
      const x = col * 20
      const y = row * 15
      diamonds.push(
        <path key={`${row}-${col}`} d={`M${x} ${y - 15}l20 15-20 15-20-15z`} />,
      )
    }
  }
  return (
    <svg
      className="rk-tile__back"
      viewBox="0 0 80 120"
      preserveAspectRatio="xMidYMid slice"
      aria-hidden="true"
    >
      {diamonds}
    </svg>
  )
}

export function Tile({
  id,
  size = 'md',
  selected,
  fresh,
  isNew,
  disabled,
  onClick,
  className,
  ref,
  ...rest
}: TileProps) {
  const joker = id !== null && isJoker(id)
  const colour = id === null ? null : colourOf(id)
  const value = id === null ? null : valueOf(id)
  let label = id === null ? 'face-down tile' : tileName(id)
  if (selected) label += ', selected'
  if (fresh) label += ', just placed'
  if (isNew) label += ', new'

  const classes = ['rk-tile', `rk-tile--${size}`]
  if (id === null) classes.push('rk-tile--back')
  else classes.push(`rk-tile--${joker ? 'joker' : colour}`)
  if (value !== null && value > 9) classes.push('rk-tile--wide')
  if (selected) classes.push('is-selected')
  if (fresh) classes.push('is-fresh')
  if (className) classes.push(className)

  const common = {
    'data-tile': id ?? undefined,
    ...rest,
    className: classes.join(' '),
    'aria-label': label,
  }
  const body = (
    <>
      {id === null && <Back />}
      {joker && (
        <>
          <Mask />
          <Shape name="joker" />
        </>
      )}
      {colour && (
        <>
          <span className="rk-tile__num">{value}</span>
          <Shape name={colour} />
        </>
      )}
      {fresh && (
        <svg className="rk-tile__star" viewBox="0 0 12 12" aria-hidden="true">
          <path d={SHAPES.joker} />
        </svg>
      )}
      {isNew && (
        <span className="rk-tile__new" aria-hidden="true">
          new
        </span>
      )}
    </>
  )

  if (!onClick)
    return (
      <span
        role="img"
        {...(common as HTMLAttributes<HTMLSpanElement>)}
        ref={ref}
      >
        {body}
      </span>
    )
  return (
    <button
      type="button"
      {...common}
      ref={ref as Ref<HTMLButtonElement>}
      aria-disabled={disabled || undefined}
      onClick={disabled ? undefined : onClick}
    >
      {body}
    </button>
  )
}
