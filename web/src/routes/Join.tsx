import { Link } from 'react-router-dom'
import { AppRoot } from '../components/AppRoot'
import { PlanetScene } from '../screens/PlanetScene'
import { RoomForm } from '../screens/RoomForm'
import { SettingsButton } from '../settings/SettingsPanel'

/**
 * The join form for an invite link. The game is not known here on purpose:
 * looking the room up would let anyone probe codes.
 */
export function JoinScreen({ code }: { code?: string }) {
  return (
    <PlanetScene>
      <section className="sb-planet__join" aria-labelledby="join-title">
        <h2 id="join-title">Join your friends</h2>
        <RoomForm initialCode={code} className="sb-planet__form" />
      </section>
      <Link className="sb-home__all" to="/">
        All games
      </Link>
    </PlanetScene>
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
