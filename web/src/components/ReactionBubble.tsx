import type { ReactionId } from '../protocol/types'
import { REACTIONS } from './reactions'

/** The transient emoji bubble next to a seat. Visual only: the table announces reactions separately. */
export function ReactionBubble({ reaction }: { reaction: ReactionId }) {
  return (
    <span className="sb-bubble" aria-hidden="true">
      {REACTIONS[reaction].emoji}
    </span>
  )
}
