import { useEffect, useRef } from 'react'
import { useGame, useGameStore } from '../../net/context'
import { errorText } from '../../net/errors'
import type { Room, RummikubView } from '../../protocol/types'
import { useSettings } from '../../settings/settings'
import { useEventSounds } from '../../sound/useEventSounds'
import { useTurnWarning } from '../../sound/useTurnWarning'
import { ActionBar } from './ActionBar'
import { DragGhost } from './DragGhost'
import { RummikubTable } from './RummikubTable'
import { soundsFor } from './sounds'
import { useRummikubControls } from './useRummikubControls'

/** The table of a running game, fed from the store. A rematch mounts a new one. */
export function LiveTable({ view, room }: { view: RummikubView; room: Room }) {
  const store = useGameStore()
  const error = useGame((s) => s.error)
  const events = useGame((s) => s.events)
  const seq = useGame((s) => s.seq)
  const reactions = useGame((s) => s.reactions)
  const { showReactions } = useSettings()
  useEventSounds(events, seq, view.you, soundsFor)
  const turnEndsAt = useGame((s) => s.turnEndsAt)
  useTurnWarning(turnEndsAt, view.current === view.you)
  const turn = useRummikubControls(view, store.send, error?.id)
  // A refusal is about the turn it was made in; drop it once that has moved on.
  const turnKey = useRef(turn.turnKey)
  useEffect(() => {
    if (turnKey.current === turn.turnKey) return
    turnKey.current = turn.turnKey
    store.dismissError()
  }, [turn.turnKey, store])
  // A local hint explains an attempt that was never sent; otherwise show the server's reason.
  const problem = turn.notice
    ? { text: turn.notice, onDismiss: turn.clearNotice }
    : error
      ? {
          text: errorText(error.code, error.msg),
          onDismiss: store.dismissError,
        }
      : undefined
  return (
    <>
      <RummikubTable
        view={view}
        players={room.players}
        code={room.code}
        rules={room.settings}
        turnEndsAt={turnEndsAt}
        onResume={() => store.send({ type: 'resume' })}
        controls={{
          ...turn,
          actions: <ActionBar turn={turn} poolEmpty={view.pool === 0} />,
        }}
        motion={{ events, seq }}
        reactions={{
          items: reactions,
          show: showReactions,
          onSend: (reaction) => store.send({ type: 'react', reaction }),
        }}
        problem={problem}
      />
      <div className="sb-vh" aria-live="polite" data-testid="move-news">
        <span key={turn.announcement.n}>{turn.announcement.text}</span>
      </div>
      {turn.drag && <DragGhost drag={turn.drag} />}
    </>
  )
}
