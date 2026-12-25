import { useParams } from 'react-router-dom'
import { AppRoot } from '../components/AppRoot'
import { useGame, useGameStore } from '../net/context'
import { errorText } from '../net/errors'
import { GameScreen } from '../screens/GameScreen'
import { Landing } from '../screens/Landing'
import { Lobby } from '../screens/Lobby'
import { SettingsButton } from '../settings/SettingsPanel'

function Resuming() {
  const store = useGameStore()
  const error = useGame((s) => s.error)
  return (
    <main className="sb-screen" role="status">
      <div className="sb-panel sb-landing">
        <p>Rejoining your room…</p>
        {error && (
          <>
            <p className="sb-help sb-help--error">
              {errorText(error.code, error.msg)}
            </p>
            <button
              type="button"
              className="sb-btn"
              onClick={() => store.leave()}
            >
              Start over
            </button>
          </>
        )}
      </div>
    </main>
  )
}

/** `/` and `/r/:code`: whichever screen the connection state calls for. */
export function Home() {
  const { code } = useParams()
  const room = useGame((s) => s.room)
  const resuming = useGame((s) => s.session !== null)
  return (
    // `/` still shows the Skip-Bo landing until #139 gives it its own game.
    <AppRoot game={room?.game ?? 'skipbo'}>
      <SettingsButton />
      {room && room.phase !== 'lobby' ? (
        <GameScreen />
      ) : room ? (
        <Lobby room={room} />
      ) : resuming ? (
        // A stored seat is being rejoined; don't flash the landing screen.
        <Resuming />
      ) : (
        <Landing initialCode={code} />
      )}
    </AppRoot>
  )
}
