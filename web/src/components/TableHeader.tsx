import type { ReactNode } from 'react'
import type { ShownReaction } from '../net/store'
import type { ReactionId } from '../protocol/types'
import { ReactionBubble } from './ReactionBubble'
import { ReactionPicker } from './ReactionPicker'
import { REACTIONS } from './reactions'
import { Toast } from './Toast'
import { TurnClock } from './TurnClock'
import { TurnIndicator } from './TurnIndicator'

export interface TableHeaderProps {
  /** The game's name block, heading included. */
  brand: ReactNode
  code: string
  /** Short badge for rules that are not the defaults. */
  badge?: string | null
  /** Whose turn it is. */
  turn: { mine: boolean; name: string; away?: boolean }
  /** The game's line under "Your turn". */
  turnSub: string
  /** Set once the game has ended; replaces the turn indicator and the controls. */
  over?: { title: string; text: string }
  /** When the current turn ends (this device's clock), if timed. */
  turnEndsAt?: number | null
  /** The recipient's seat. */
  you: number
  nameOf: (seat: number) => string
  /** The reactions showing now, by seat. */
  bubbles: Map<number, ShownReaction>
  /** Sends a quick reaction; omit to hide the picker. */
  onReact?: (reaction: ReactionId) => void
}

/** The top of every game table: brand, room, turn, clock and reactions. */
export function TableHeader({
  brand,
  code,
  badge,
  turn,
  turnSub,
  over,
  turnEndsAt,
  you,
  nameOf,
  bubbles,
  onReact,
}: TableHeaderProps) {
  const mine = bubbles.get(you)
  return (
    <>
      <header className="sb-hud">
        <div className="sb-hud__left">
          {brand}
          <span className="sb-roomchip">
            <span>Room</span>
            <b>{code}</b>
          </span>
          {badge && (
            <span className="sb-roomchip">
              <span>Rules</span>
              <b>{badge}</b>
            </span>
          )}
        </div>
        {over ? (
          <Toast tone="event" title={over.title} text={over.text} />
        ) : (
          <TurnIndicator {...turn} sub={turnSub} />
        )}
        <div className="sb-hud__right">
          {!over && <TurnClock endsAt={turnEndsAt ?? null} mine={turn.mine} />}
          {mine && <ReactionBubble reaction={mine.reaction} />}
          {onReact && !over && <ReactionPicker onSend={onReact} />}
        </div>
      </header>
      {/* Spoken for screen readers; the bubbles themselves are visual only. */}
      <div className="sb-vh" aria-live="polite">
        {[...bubbles.values()].map((b) => (
          <span key={b.id}>
            {b.seat === you ? 'You' : nameOf(b.seat)}:{' '}
            {REACTIONS[b.reaction].label}
          </span>
        ))}
      </div>
    </>
  )
}
