import { render } from '@testing-library/react'
import axe from 'axe-core'
import { MemoryRouter } from 'react-router-dom'
import { skipbo } from './games/registry'
import { RummikubTable } from './games/rummikub/RummikubTable'
import { GameTable } from './games/skipbo/components/GameTable'
import { GameContext } from './net/context'
import { fakeStore } from './net/testing'
import fixtures from './protocol/fixtures/game-3p.json'
import game2p from './protocol/fixtures/game-2p.json'
import game4p from './protocol/fixtures/game-4p.json'
import gameOver from './protocol/fixtures/game-over.json'
import lobby from './protocol/fixtures/lobby.json'
import rummikub4p from './protocol/fixtures/rummikub-4p.json'
import rummikubBlocked from './protocol/fixtures/rummikub-blocked.json'
import rummikubFull from './protocol/fixtures/rummikub-full.json'
import rummikubStart from './protocol/fixtures/rummikub-start.json'
import type { SkipboView, Room, RummikubView } from './protocol/types'
import { GameOver } from './screens/GameOver'
import { GameLanding } from './screens/GameLanding'
import { LobbyView } from './screens/Lobby'
import { HomeScreen } from './routes/Home'
import { JoinScreen } from './routes/Join'

// Colour contrast needs real layout; it is checked in a browser (see the PR notes).
async function violations(container: HTMLElement) {
  const res = await axe.run(container, {
    rules: { 'color-contrast': { enabled: false } },
  })
  return res.violations.map((v) => `${v.id}: ${v.nodes[0].html}`)
}

const names = ['Ada', 'Bo', 'Cy', 'Dee'].map((name) => ({
  name,
  connected: true,
  away: false,
  ready: false,
}))

describe('accessibility (axe)', () => {
  it.each([
    ['home', <HomeScreen />],
    ['join', <JoinScreen code="K7QWM" />],
    ['game landing', <GameLanding module={skipbo} />],
  ])('%s has no violations', async (_, screen) => {
    const { store } = fakeStore()
    const { container } = render(
      <MemoryRouter>
        <GameContext.Provider value={store}>{screen}</GameContext.Provider>
      </MemoryRouter>,
    )
    expect(await violations(container)).toEqual([])
  })

  it('lobby has no violations', async () => {
    const { container } = render(
      <LobbyView
        module={skipbo}
        room={lobby.room as Room}
        onStart={() => {}}
        onLeave={() => {}}
      />,
    )
    expect(await violations(container)).toEqual([])
  })

  it.each([
    ['2p', game2p],
    ['3p', fixtures],
    ['4p', game4p],
  ])('the %s table has no violations', async (_, f) => {
    const view = f.view as SkipboView
    const { container } = render(
      <GameTable
        view={view}
        players={names.slice(0, view.players.length)}
        code="K7QWM"
      />,
    )
    expect(await violations(container)).toEqual([])
  })

  it.each([
    ['empty', rummikubStart],
    ['4p', rummikub4p],
    ['full', rummikubFull],
    ['finished', rummikubBlocked],
  ])('the %s Rummikub table has no violations', async (_, f) => {
    const view = f.view as RummikubView
    const { container } = render(
      <RummikubTable
        view={view}
        players={names.slice(0, view.players.length)}
        code="K7QWM"
      />,
    )
    expect(await violations(container)).toEqual([])
  })

  it('a Rummikub table with picked-up tiles has no violations', async () => {
    const view = rummikub4p.view as RummikubView
    const rack = view.players[0].rack!
    const { container } = render(
      <RummikubTable
        view={view}
        players={names}
        code="K7QWM"
        controls={{
          sets: view.table,
          rack,
          selected: [rack[0]],
          setStates: ['valid', 'invalid'],
          targets: [0],
          disabled: false,
          onToggle: () => {},
          onMove: () => {},
        }}
      />,
    )
    expect(await violations(container)).toEqual([])
  })

  it('game over has no violations', async () => {
    const { container } = render(
      <GameOver
        module={skipbo}
        view={gameOver.view as SkipboView}
        players={names.map((n, i) => ({ ...n, ready: i === 0 }))}
        host={0}
        onRematch={() => {}}
        onStartNow={() => {}}
        onLeave={() => {}}
      />,
    )
    expect(await violations(container)).toEqual([])
  })
})
