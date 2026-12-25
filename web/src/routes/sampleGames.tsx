import type { ReactNode } from 'react'
import type { HomeScreenProps } from './Home'

type SampleGame = NonNullable<HomeScreenProps['games']>[number]

const sample = (
  tone: string,
  name: string,
  tagline: string,
  art: ReactNode,
): SampleGame => ({
  // Not a real game: this only has to be unique and lead nowhere.
  id: tone as SampleGame['id'],
  name,
  tagline,
  Card: () => (
    <span className={`gallery-game gallery-game--${tone}`} aria-hidden="true">
      <span className="gallery-game__art">{art}</span>
      <span>
        <b>{name}</b>
        <small>{tagline}</small>
      </span>
    </span>
  ),
})

/** Stand-ins for the gallery: is the home page still right with a loud neighbour, and with four games? */
export const sampleGames: SampleGame[] = [
  sample(
    'loud',
    'Clays Cijfer Polonaise',
    '2 to 4 players',
    <>
      <i>7</i>
      <i>8</i>
      <i>9</i>
    </>,
  ),
  sample('sea', 'A third game', '2 to 6 players', <i>?</i>),
  sample('plum', 'A fourth game', '3 to 5 players', <i>?</i>),
]
