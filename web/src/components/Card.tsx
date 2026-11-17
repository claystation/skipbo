import type { Card as CardValue } from '../protocol/types'

export interface CardProps {
  /** 1-12, 0 for a wild, null for a face-down card. */
  value: CardValue | null
  size?: 'md' | 'sm'
  selected?: boolean
  legal?: boolean
  disabled?: boolean
  /** Makes the card a button. */
  onClick?: () => void
}

function band(value: CardValue) {
  return value <= 4 ? 'low' : value <= 8 ? 'mid' : 'high'
}

function cardLabel(value: CardValue | null) {
  if (value === null) return 'Face-down card'
  return value === 0 ? 'Skip-Bo wild' : `Card ${value}`
}

export function Card({
  value,
  size = 'md',
  selected,
  legal,
  disabled,
  onClick,
}: CardProps) {
  const kind = value === null ? 'back' : value === 0 ? 'wild' : 'number'
  const common = {
    className: 'card',
    'data-kind': kind,
    'data-size': size,
    'data-band': value ? band(value) : undefined,
    'data-legal': legal || undefined,
    'aria-label': cardLabel(value),
  }
  const face = value === null ? null : value === 0 ? 'SKIP-BO' : value
  if (!onClick) return <span {...common}>{face}</span>
  return (
    <button
      type="button"
      {...common}
      aria-pressed={selected ?? false}
      disabled={disabled}
      onClick={onClick}
    >
      {face}
    </button>
  )
}
