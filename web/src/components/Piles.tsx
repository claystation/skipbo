import type { Card as CardValue } from '../protocol/types'
import { Card } from './Card'
import { Slot } from './Slot'

interface PileProps {
  legal?: boolean
  selected?: boolean
  disabled?: boolean
  onSelect?: () => void
}

/** A build pile; `height` is both its size and its top number (0 = empty). */
export function BuildPile({
  height,
  index,
  legal,
  onSelect,
}: PileProps & { height: number; index: number }) {
  const label = `Build ${index + 1}`
  return (
    <Slot
      label={label}
      legal={legal}
      onClick={onSelect}
      count={height > 0 ? height : undefined}
    >
      {height > 0 && <Card value={height} />}
    </Slot>
  )
}

/** A discard pile, bottom to top; only the top card is shown. */
export function DiscardPile({
  cards,
  index,
  legal,
  selected,
  disabled,
  onSelect,
}: PileProps & { cards: CardValue[]; index: number }) {
  const top = cards.at(-1)
  return (
    <Slot
      label={`Discard ${index + 1}`}
      count={cards.length}
      legal={legal}
      selected={selected}
      disabled={disabled}
      onClick={onSelect}
    >
      {top !== undefined && <Card value={top} size="sm" />}
    </Slot>
  )
}

export function StockPile({
  count,
  top,
  selected,
  disabled,
  onSelect,
}: Pick<PileProps, 'selected' | 'disabled' | 'onSelect'> & {
  count: number
  top: CardValue | null
}) {
  return (
    <Slot
      label="Stock"
      count={count}
      selected={selected}
      disabled={disabled}
      onClick={onSelect}
    >
      {top !== null && <Card value={top} />}
    </Slot>
  )
}

export function DrawPile({ count }: { count: number }) {
  return (
    <Slot label="Draw" count={count}>
      {count > 0 && <Card value={null} />}
    </Slot>
  )
}
