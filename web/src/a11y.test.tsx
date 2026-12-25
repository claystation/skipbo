import { render } from '@testing-library/react'
import axe from 'axe-core'
import { skipbo } from './games/skipbo'
import { GameTable } from './games/skipbo/components/GameTable'
import { GameContext } from './net/context'
import { fakeStore } from './net/testing'
import fixtures from './protocol/fixtures/game-3p.json'
import game2p from './protocol/fixtures/game-2p.json'
import game4p from './protocol/fixtures/game-4p.json'
import gameOver from './protocol/fixtures/game-over.json'
import lobby from './protocol/fixtures/lobby.json'
import type { GameView, Room } from './protocol/types'
import { GameOver } from './screens/GameOver'
import { Landing } from './screens/Landing'
import { LobbyView } from './screens/Lobby'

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
  it('landing has no violations', async () => {
    const { store } = fakeStore()
    const { container } = render(
      <GameContext.Provider value={store}>
        <Landing />
      </GameContext.Provider>,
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
    const view = f.view as GameView
    const { container } = render(
      <GameTable
        view={view}
        players={names.slice(0, view.players.length)}
        code="K7QWM"
      />,
    )
    expect(await violations(container)).toEqual([])
  })

  it('game over has no violations', async () => {
    const { container } = render(
      <GameOver
        module={skipbo}
        view={gameOver.view as GameView}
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
