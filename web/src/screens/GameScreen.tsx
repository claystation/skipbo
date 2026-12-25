import { moduleFor } from '../games/registry'
import { useGame, useGameStore } from '../net/context'
import { useLeaveRoom } from '../routes/navigation'
import { GameOver } from './GameOver'
import { UnknownGame } from './UnknownGame'

/** The live game: the table fed from the store. Renders nothing until the first snapshot. */
export function GameScreen() {
  const view = useGame((s) => s.view)
  const room = useGame((s) => s.room)
  const store = useGameStore()
  const leave = useLeaveRoom()
  if (!room) return <WaitingForGame />
  const module = moduleFor(room.game)
  if (!module) return <UnknownGame />
  if (!view) return <WaitingForGame />
  if (view.winner !== null)
    return (
      <GameOver
        module={module}
        view={view}
        players={room.players}
        host={room.host}
        rules={room.settings}
        onRematch={() => store.send({ type: 'rematch' })}
        onStartNow={() => store.send({ type: 'start_game' })}
        onLeave={leave}
      />
    )
  return <module.Table view={view} room={room} />
}

function WaitingForGame() {
  return (
    <main className="sb-screen" role="status">
      Dealing the cards…
    </main>
  )
}
