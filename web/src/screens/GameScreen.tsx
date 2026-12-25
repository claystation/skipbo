import { GameTable } from '../games/skipbo/components/GameTable'
import { GameOver } from './GameOver'
import { useTableControls } from '../games/skipbo/interaction/useTableControls'
import { useGame, useGameStore } from '../net/context'
import { errorText } from '../net/errors'
import { useSettings } from '../settings/settings'
import { useEventSounds } from '../sound/useEventSounds'
import { useTurnWarning } from '../sound/useTurnWarning'
import type { GameView, Room } from '../protocol/types'

/** The live game: the table fed from the store. Renders nothing until the first snapshot. */
export function GameScreen() {
  const view = useGame((s) => s.view)
  const room = useGame((s) => s.room)
  const store = useGameStore()
  if (!view || !room) return <WaitingForGame />
  if (view.winner !== null)
    return (
      <GameOver
        view={view}
        players={room.players}
        host={room.host}
        rules={room.settings}
        onRematch={() => store.send({ type: 'rematch' })}
        onStartNow={() => store.send({ type: 'start_game' })}
        onLeave={() => store.leave()}
      />
    )
  return <LiveTable view={view} room={room} />
}

function LiveTable({ view, room }: { view: GameView; room: Room }) {
  const store = useGameStore()
  const error = useGame((s) => s.error)
  const events = useGame((s) => s.events)
  const seq = useGame((s) => s.seq)
  const reactions = useGame((s) => s.reactions)
  const { showReactions } = useSettings()
  useEventSounds(events, seq, view.you)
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

function WaitingForGame() {
  return (
    <main className="sb-screen" role="status">
      Dealing the cards…
    </main>
  )
}
