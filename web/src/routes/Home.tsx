import { Link } from 'react-router-dom'
import { AppRoot } from '../components/AppRoot'
import { listedModules } from '../games/registry'
import type { GameModule } from '../games/types'
import { PlanetScene } from '../screens/PlanetScene'
import { RoomForm } from '../screens/RoomForm'
import { SettingsButton } from '../settings/SettingsPanel'

export interface HomeScreenProps {
  /** The games on offer. */
  games?: Pick<GameModule, 'id' | 'name' | 'tagline' | 'Card'>[]
}

/** The home page: one card per listed game, and a form to join a room by code. */
export function HomeScreen({ games = listedModules() }: HomeScreenProps) {
  return (
    <PlanetScene>
      <h2 className="sb-planet__label">Pick a game</h2>
      <ul className="sb-home__games">
        {games.map(({ id, name, tagline, Card }) => (
          <li key={id}>
            <Link
              className="sb-home__card"
              to={`/${id}`}
              aria-label={`${name}: ${tagline}`}
            >
              <Card />
            </Link>
          </li>
        ))}
      </ul>
      <section className="sb-planet__join" aria-labelledby="join-title">
        <h2 id="join-title">Got a room code?</h2>
        <RoomForm className="sb-planet__form" />
      </section>
    </PlanetScene>
  )
}

/** `/`. */
export function Home() {
  return (
    <AppRoot game="planet">
      <SettingsButton />
      <HomeScreen />
    </AppRoot>
  )
}
