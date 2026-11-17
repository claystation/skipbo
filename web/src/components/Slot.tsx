import type { ReactNode } from 'react'

export interface SlotProps {
  label: string
  count?: number
  legal?: boolean
  selected?: boolean
  disabled?: boolean
  onClick?: () => void
  children?: ReactNode
}

/** A labelled well that holds a pile's top card; the shared base of all piles. */
export function Slot({
  label,
  count,
  legal,
  selected,
  disabled,
  onClick,
  children,
}: SlotProps) {
  const inner = (
    <>
      <span className="slot__well">
        {children}
        {count !== undefined && count > 0 && (
          <span className="slot__count" aria-label={`${count} cards`}>
            {count}
          </span>
        )}
      </span>
      <span>{label}</span>
    </>
  )
  const props = {
    className: 'slot',
    'data-legal': legal || undefined,
    'data-selected': selected || undefined,
  }
  if (!onClick) return <span {...props}>{inner}</span>
  return (
    <button
      type="button"
      {...props}
      aria-pressed={selected ?? false}
      disabled={disabled}
      onClick={onClick}
    >
      {inner}
    </button>
  )
}
