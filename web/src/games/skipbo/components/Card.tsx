import type { CSSProperties } from 'react'
import type { Card as CardValue } from '../../../protocol/types'
import { useCardBack } from './cardBacks'

export interface CardProps {
  /** 1-12, 0 for a wild, null for a face-down card, undefined for an empty well. */
  value: CardValue | null | undefined
  /** Smaller sizes used for opponents; the default size comes from context. */
  size?: 'sm' | 'xs'
  /** Shown on an empty well instead of a card (`value` is `undefined`). */
  emptyHint?: string
  /** Face-down cards pick a new back image when this changes (e.g. a pile's count). */
  backKey?: unknown
  selected?: boolean
  disabled?: boolean
  /** Fan transform for hand cards. */
  fan?: { rot: number; dy: number }
  /** Makes the card a button. */
  onClick?: () => void
  /** Marks the card as draggable; see interaction/moves. */
  dragId?: string
}

/** Value groups pair an ink colour with a glyph and band pattern, never colour alone. */
function group(value: CardValue) {
  return value === 0 ? 'skipbo' : value <= 4 ? 'g1' : value <= 8 ? 'g2' : 'g3'
}

function cardLabel(value: CardValue | null | undefined) {
  if (value === undefined) return 'Empty'
  if (value === null) return 'Face-down card'
  return value === 0 ? 'Skip-Bo' : `Card ${value}`
}

function Face({ text }: { text: string }) {
  return (
    <>
      <span className="sb-card__band" />
      <span className="sb-card__idx">
        <b>{text}</b>
        <i className="sb-card__glyph" />
      </span>
      <span className="sb-card__num">{text}</span>
      <span className="sb-card__idx sb-card__idx--br">
        <b>{text}</b>
        <i className="sb-card__glyph" />
      </span>
    </>
  )
}

export function Card({
  value,
  size,
  emptyHint,
  backKey,
  selected,
  disabled,
  fan,
  onClick,
  dragId,
}: CardProps) {
  const text = value === 0 ? 'W' : String(value)
  const backImg = useCardBack(value === null, backKey)
  const classes = ['sb-card']
  if (size) classes.push(`sb-card--${size}`)
  if (value === null)
    classes.push('sb-card--back', ...(backImg ? ['sb-card--back-img'] : []))
  else if (value === undefined) classes.push('sb-card--empty')
  else classes.push(`sb-card--${group(value)}`)
  if (onClick) classes.push('sb-card--btn')
  if (selected) classes.push('is-selected')
  if (disabled) classes.push('is-inert')
  const common = {
    className: classes.join(' '),
    'aria-label': cardLabel(value),
    'data-source': dragId,
    'data-value': typeof value === 'number' ? value : undefined, // 0 = Skip-Bo; read by the e2e bot
  }
  const vars: Record<string, string> = {}
  if (fan)
    Object.assign(vars, { '--rot': `${fan.rot}deg`, '--dy': `${fan.dy}px` })
  if (backImg) vars['--back-img'] = `url("${backImg}")`
  const style = Object.keys(vars).length ? (vars as CSSProperties) : undefined
  const body =
    value === undefined ? (
      <span className="sb-card__num">{emptyHint}</span>
    ) : value === null ? null : (
      <Face text={text} />
    )
  if (!onClick)
    return (
      <span role="img" {...common} style={style}>
        {body}
      </span>
    )
  return (
    <button
      type="button"
      {...common}
      style={style}
      aria-pressed={selected ?? false}
      aria-disabled={disabled || undefined}
      onClick={disabled ? undefined : onClick}
    >
      {body}
    </button>
  )
}
