import { Conga } from './Conga'

/**
 * Rummikub on the home page: the carnival in small. `rk-tokens` gives the card
 * the game's own colours, because the planet page replaces the general ones.
 */
export function HomeCard() {
  return (
    <span className="rk-homecard rk-tokens" aria-hidden="true">
      <Conga tiles={[16, 17, 104]} />
      <span className="rk-homecard__text">
        <span className="rk-homecard__clays">Clays</span>
        <span className="rk-homecard__name">Cijfer Polonaise</span>
        <span className="rk-homecard__players">2 to 4 players</span>
      </span>
    </span>
  )
}
