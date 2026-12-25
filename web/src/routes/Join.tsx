import { Link } from 'react-router-dom'
import { AppRoot } from '../components/AppRoot'
import { RoomForm } from '../screens/RoomForm'
import { SettingsButton } from '../settings/SettingsPanel'

/**
 * The join form for an invite link. The game is not known here on purpose:
 * looking the room up would let anyone probe codes.
 */
export function JoinScreen({ code }: { code?: string }) {
  return (
    <main className="sb-screen">
      <section className="sb-panel sb-landing sb-home">
        <h1 className="sb-wordmark sb-landing__title">Clays Spellen Planeet</h1>
        <h2 className="sb-label">Join with a code</h2>
        <RoomForm initialCode={code} />
        <Link className="sb-home__all" to="/">
          All games
        </Link>
      </section>
    </main>
  )
}

/** `/r/:code`. */
export function Join({ code }: { code?: string }) {
  return (
    <AppRoot game="planet">
      <SettingsButton />
      <JoinScreen code={code} />
    </AppRoot>
  )
}
