import { useLocation } from 'react-router-dom'
import { AppRoot } from '../components/AppRoot'
import { useGame } from '../net/context'
import { errorText } from '../net/errors'
import { GameScreen } from '../screens/GameScreen'
import { Lobby } from '../screens/Lobby'
import { SettingsButton } from '../settings/SettingsPanel'
import { gameOfPath, useLeaveRoom } from './navigation'

/** Rejoining the stored seat; a refused rejoin keeps its error on screen. */
function Resuming() {
  const error = useGame((s) => s.error)
  const leave = useLeaveRoom()
  return (
    <main className="sb-screen" role="status">
      <div className="sb-panel sb-landing">
        <p>Rejoining your room…</p>
        {error && (
          <>
            <p className="sb-help sb-help--error">
              {errorText(error.code, error.msg)}
            </p>
            <button type="button" className="sb-btn" onClick={leave}>
              Start over
            </button>
          </>
        )}
      </div>
    </main>
  )
}

/**
 * The lobby, the table or the rejoin screen for the seat this device holds,
 * shown on every path. Its game is the room's, else the path's, else the planet look.
 */
export function SeatScreen() {
  const room = useGame((s) => s.room)
  const resuming = useGame((s) => s.session !== null)
  const { pathname } = useLocation()
  const game = room?.game ?? gameOfPath(pathname)?.id ?? 'planet'
  return (
    <AppRoot game={game}>
      <SettingsButton />
      {room && room.phase !== 'lobby' ? (
        <GameScreen />
      ) : room ? (
        <Lobby room={room} />
      ) : resuming ? (
        <Resuming />
      ) : null}
    </AppRoot>
  )
}
