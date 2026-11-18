import { useGame } from '../net/context'
import { GameTable } from '../components/GameTable'

/** The live game: the table fed from the store. Renders nothing until the first snapshot. */
export function GameScreen() {
  const view = useGame((s) => s.view)
  const room = useGame((s) => s.room)
  if (!view || !room) return <WaitingForGame />
  return <GameTable view={view} players={room.players} code={room.code} />
}

function WaitingForGame() {
  return (
    <main className="sb-screen" role="status">
      Dealing the cards…
    </main>
  )
}
