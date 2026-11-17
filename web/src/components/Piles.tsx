import type { Card as CardValue } from '../protocol/types'
import { Card } from './Card'
import { Slot } from './Slot'

interface PileProps {
  legal?: boolean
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
  onSelect,
}: PileProps & { cards: CardValue[]; index: number; selected?: boolean }) {
  const top = cards.at(-1)
  return (
    <Slot
      label={`Discard ${index + 1}`}
      count={cards.length}
      legal={legal}
      onClick={onSelect}
    >
      {top !== undefined && (
        <Card
          value={top}
          size="sm"
          selected={selected}
          // The slot is the button; the card inside stays presentational.
        />
      )}
    </Slot>
  )
}

export function StockPile({
  count,
  top,
  selected,
  onSelect,
}: {
  count: number
  top: CardValue | null
  selected?: boolean
  onSelect?: () => void
}) {
  return (
    <Slot label="Stock" count={count} onClick={onSelect}>
      {top !== null && <Card value={top} selected={selected} />}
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
