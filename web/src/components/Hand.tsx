import type { Card as CardValue } from '../protocol/types'
import { Card } from './Card'

export interface HandProps {
  cards: CardValue[]
  selected?: number | null
  disabled?: boolean
  onSelect?: (index: number) => void
}

export function Hand({ cards, selected, disabled, onSelect }: HandProps) {
  return (
    <div className="hand" role="group" aria-label="Your hand">
      {cards.map((value, i) => (
        <Card
          // Hands are tiny and reorder freely; index is the identity.
          key={i}
          value={value}
          selected={selected === i}
          disabled={disabled}
          onClick={onSelect && (() => onSelect(i))}
        />
      ))}
    </div>
  )
}
