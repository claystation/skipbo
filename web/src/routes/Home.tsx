import { Link } from 'react-router-dom'
import { AppRoot } from '../components/AppRoot'
import { listedModules } from '../games/registry'
import { RoomForm } from '../screens/RoomForm'
import { SettingsButton } from '../settings/SettingsPanel'

/** The home page: one card per listed game, and a form to join a room by code. */
export function HomeScreen() {
  return (
    <main className="sb-screen">
      <section className="sb-panel sb-landing sb-home">
        <h1 className="sb-wordmark sb-landing__title">Clays Spellen Planeet</h1>
        <h2 className="sb-label">Pick a game</h2>
        <ul className="sb-home__games">
          {listedModules().map((m) => (
            <li key={m.id}>
              <Link className="sb-home__card" to={`/${m.id}`}>
                <span className="sb-home__name">{m.name}</span>
                <span className="sb-home__tagline">{m.tagline}</span>
              </Link>
            </li>
          ))}
        </ul>
        <h2 className="sb-label">Join with a code</h2>
        <RoomForm />
      </section>
    </main>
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
