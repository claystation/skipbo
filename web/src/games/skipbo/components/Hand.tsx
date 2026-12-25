import type { Card as CardValue } from '../../../protocol/types'
import { Card } from './Card'

export interface HandProps {
  cards: CardValue[]
  selected?: number | null
  /** Not your turn: cards are inert and dimmed. */
  waiting?: boolean
  onSelect?: (index: number) => void
  /** `data-source` for card `index`, enabling drags. */
  dragId?: (index: number) => string
}

export function Hand({
  cards,
  selected,
  waiting,
  onSelect,
  dragId,
}: HandProps) {
  const mid = (cards.length - 1) / 2
  return (
    <div
      className={`sb-hand${waiting ? ' sb-hand--waiting' : ''}`}
      role="group"
      aria-label="Your hand"
    >
      <p className={`sb-hand__empty${cards.length ? ' is-hidden' : ''}`}>
        Your hand is empty. It refills at the start of your turn.
      </p>
      {cards.map((value, i) => {
        const d = i - mid
        return (
          <Card
            // Hands are tiny and reorder freely; index is the identity.
            key={i}
            value={value}
            selected={selected === i}
            disabled={waiting}
            fan={{ rot: Math.round(d * 32) / 10, dy: Math.round(d * d * 2.2) }}
            onClick={onSelect && (() => onSelect(i))}
            dragId={onSelect && !waiting ? dragId?.(i) : undefined}
          />
        )
      })}
    </div>
  )
}
