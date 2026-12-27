import { useGame, useGameStore } from '../../../net/context'
import { errorText } from '../../../net/errors'
import type { SkipboView, Room } from '../../../protocol/types'
import { useSettings } from '../../../settings/settings'
import { useEventSounds } from '../../../sound/useEventSounds'
import { useTurnWarning } from '../../../sound/useTurnWarning'
import { GameTable } from '../components/GameTable'
import { useTableControls } from '../interaction/useTableControls'
import { soundsFor } from '../sounds'

/** The table of a running game, fed from the store. */
export function LiveTable({ view, room }: { view: SkipboView; room: Room }) {
  const store = useGameStore()
  const error = useGame((s) => s.error)
  const events = useGame((s) => s.events)
  const seq = useGame((s) => s.seq)
  const reactions = useGame((s) => s.reactions)
  const { showReactions } = useSettings()
  useEventSounds(events, seq, view.you, soundsFor)
  const turnEndsAt = useGame((s) => s.turnEndsAt)
  useTurnWarning(turnEndsAt, view.current === view.you)
  const controls = useTableControls(view, store.send, error?.id)
  // A local hint explains an attempt that was never sent; otherwise show the server's reason.
  const problem = controls.notice
    ? { text: controls.notice, onDismiss: controls.clearNotice }
    : error
      ? {
          text: errorText(error.code, error.msg),
          onDismiss: store.dismissError,
        }
      : undefined
  return (
    <GameTable
      view={view}
      players={room.players}
      code={room.code}
      rules={room.settings}
      turnEndsAt={turnEndsAt}
      onResume={() => store.send({ type: 'resume' })}
      controls={controls}
      motion={{ events, seq }}
      reactions={{
        items: reactions,
        show: showReactions,
        onSend: (reaction) => store.send({ type: 'react', reaction }),
      }}
      problem={problem}
    />
  )
}
