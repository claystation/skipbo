import type { ReactNode } from 'react'
import { Icon } from '../../components/Icon'
import { OPENING_POINTS, type RummikubTurn } from './useRummikubControls'

function Action({
  off,
  onClick,
  className = '',
  children,
}: {
  off: boolean
  onClick: () => void
  className?: string
  children: ReactNode
}) {
  // aria-disabled, so the focus stays on the button while waiting.
  return (
    <button
      type="button"
      className={`sb-btn rk-actions__btn ${className}${off ? ' is-disabled' : ''}`}
      aria-disabled={off || undefined}
      onClick={off ? undefined : onClick}
    >
      {children}
    </button>
  )
}

/** The turn's buttons: Play, Undo, Reset and Draw tile or Pass turn. */
export function ActionBar({
  turn,
  poolEmpty,
}: {
  turn: RummikubTurn
  poolEmpty: boolean
}) {
  const off = turn.disabled || turn.waiting
  const points = !turn.disabled && turn.placed > 0 ? turn.points : null
  const giveUp = poolEmpty ? 'Pass' : 'Draw'
  return (
    <>
      <Action
        off={off}
        onClick={turn.play}
        className="sb-btn--primary rk-actions__play"
      >
        <span>
          {turn.placed > 0 && !turn.disabled ? `Play ${turn.placed}` : 'Play'}
        </span>{' '}
        {points !== null && (
          <span className="rk-actions__points">
            {points < OPENING_POINTS && <Icon name="alert" />}
            {points} of {OPENING_POINTS} points
          </span>
        )}
      </Action>
      <Action off={off || !turn.canUndo} onClick={turn.undo}>
        Undo
      </Action>
      <Action off={off || !turn.canUndo} onClick={turn.reset}>
        Reset
      </Action>
      <Action
        off={off}
        onClick={poolEmpty ? turn.pass : turn.draw}
        className={turn.confirm ? 'rk-actions__confirm' : ''}
      >
        {turn.confirm
          ? `${giveUp} and put your tiles back?`
          : poolEmpty
            ? 'Pass turn'
            : 'Draw tile'}
      </Action>
    </>
  )
}
