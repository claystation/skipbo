import { useId, useState } from 'react'
import { REACTION_IDS, type ReactionId } from '../protocol/types'
import { REACTIONS } from './reactions'

/** A button that opens a small row of quick reactions; picking one sends it and closes the row. */
export function ReactionPicker({
  onSend,
}: {
  onSend: (reaction: ReactionId) => void
}) {
  const [open, setOpen] = useState(false)
  const id = useId()
  return (
    <div
      className="sb-react"
      onKeyDown={(e) => {
        if (e.key === 'Escape') setOpen(false)
      }}
    >
      <button
        type="button"
        className="sb-btn sb-btn--ghost sb-react__toggle"
        aria-label="Send a reaction"
        aria-expanded={open}
        aria-controls={open ? id : undefined}
        onClick={() => setOpen(!open)}
      >
        <span aria-hidden="true">😀</span>
      </button>
      {open && (
        <div
          id={id}
          className="sb-react__menu"
          role="group"
          aria-label="Reactions"
        >
          {REACTION_IDS.map((r) => (
            <button
              key={r}
              type="button"
              className="sb-btn sb-btn--ghost sb-react__item"
              aria-label={REACTIONS[r].label}
              title={REACTIONS[r].label}
              onClick={() => {
                onSend(r)
                setOpen(false)
              }}
            >
              <span aria-hidden="true">{REACTIONS[r].emoji}</span>
            </button>
          ))}
        </div>
      )}
    </div>
  )
}
