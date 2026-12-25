import { useEffect, useRef } from 'react'
import type { Card as CardValue } from '../../../protocol/types'
import { Card } from './Card'

export interface DiscardViewerProps {
  /** Whose pile this is, e.g. "Your" or "Ana’s". */
  owner: string
  index: number
  /** Bottom to top. */
  cards: CardValue[]
  onClose: () => void
}

/** Lists every card of one discard pile in order; only the top card can be played. */
export function DiscardViewer({
  owner,
  index,
  cards,
  onClose,
}: DiscardViewerProps) {
  const closeRef = useRef<HTMLButtonElement>(null)
  // Latest onClose, so the effect below runs once per open rather than on every render.
  const onCloseRef = useRef(onClose)
  useEffect(() => {
    onCloseRef.current = onClose
  })
  useEffect(() => {
    const opener = document.activeElement as HTMLElement | null
    closeRef.current?.focus()
    // Capture phase, so Escape closes only the viewer and does not also drop
    // the selected card (useTableControls) or close other panels beneath it.
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        e.stopPropagation()
        onCloseRef.current()
      } else if (e.key === 'Tab') {
        // The only focusable control is Close: keep focus inside the modal.
        e.preventDefault()
        closeRef.current?.focus()
      }
    }
    document.addEventListener('keydown', onKey, true)
    return () => {
      document.removeEventListener('keydown', onKey, true)
      if (opener?.isConnected) opener.focus()
    }
  }, [])
  const title = `${owner} discard pile ${index + 1}`
  return (
    <div className="sb-viewer__backdrop" onClick={onClose}>
      <div
        className="sb-viewer"
        role="dialog"
        aria-modal="true"
        aria-label={title}
        onClick={(e) => e.stopPropagation()}
        onPointerDown={(e) => e.stopPropagation()}
      >
        <header className="sb-viewer__head">
          <h2>{title}</h2>
          <button
            ref={closeRef}
            type="button"
            className="sb-btn"
            onClick={onClose}
          >
            Close
          </button>
        </header>
        {cards.length === 0 ? (
          <p className="sb-viewer__empty">This pile is empty.</p>
        ) : (
          <>
            <ol className="sb-viewer__cards">
              {cards.map((c, i) => (
                <li key={i} className="sb-viewer__item sb-ctx-md">
                  <Card value={c} />
                  <span className="sb-viewer__label">
                    {i === 0 && cards.length > 1
                      ? 'Bottom'
                      : i === cards.length - 1
                        ? 'Top'
                        : ''}
                  </span>
                </li>
              ))}
            </ol>
            <p className="sb-viewer__hint">
              Bottom to top. Only the top card can be played.
            </p>
          </>
        )}
      </div>
    </div>
  )
}
