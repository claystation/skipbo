import { Link } from 'react-router-dom'
import type { GameModule } from '../games/types'
import { RoomForm } from './RoomForm'

/** A game's own landing: its hero, and the form that creates or joins a room. */
export function GameLanding({ module }: { module: GameModule }) {
  const { Hero } = module
  return (
    <main className="sb-screen sb-stage">
      <div className="sb-stage__col">
        <Hero />
        <div className="sb-stage__ring">
          <RoomForm game={module.id} className="sb-stage__form" />
        </div>
        <Link className="sb-home__all" to="/">
          All games
        </Link>
      </div>
    </main>
  )
}
