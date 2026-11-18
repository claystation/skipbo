import { useParams } from 'react-router-dom'
import { AppRoot } from '../components/AppRoot'
import { useGame } from '../net/context'
import { Landing } from '../screens/Landing'
import { Lobby } from '../screens/Lobby'

/** `/` and `/r/:code`: whichever screen the connection state calls for. */
export function Home() {
  const { code } = useParams()
  const room = useGame((s) => s.room)
  const resuming = useGame((s) => s.session !== null)
  return (
    <AppRoot>
      {room ? (
        <Lobby room={room} />
      ) : resuming ? (
        // A stored seat is being rejoined; don't flash the landing screen.
        <main className="sb-screen" role="status">
          Rejoining your room…
        </main>
      ) : (
        <Landing initialCode={code} />
      )}
    </AppRoot>
  )
}
