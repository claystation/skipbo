import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import { vi } from 'vitest'
import { skipbo } from '../games/registry'
import { GameContext } from '../net/context'
import { fakeStore } from '../net/testing'
import gameOver from '../protocol/fixtures/game-over.json'
import gameOver4p from '../protocol/fixtures/game-over-4p.json'
import lobby from '../protocol/fixtures/lobby.json'
import type { SkipboView, Room } from '../protocol/types'
import { GameOver } from './GameOver'
import { GameScreen } from './GameScreen'

const view = gameOver.view as SkipboView
// The fixture is a two-player game; the roster tests need a third seat.
const view3: SkipboView = {
  ...view,
  players: [...view.players, view.players[1]],
}
const players = [
  { name: 'Ada', connected: true, away: false, ready: false },
  { name: 'Bo', connected: true, away: false, ready: false },
  { name: 'Cy', connected: true, away: false, ready: false },
]

function renderOver(
  over: Partial<Parameters<typeof GameOver>[0]> = {},
  handlers = {},
) {
  return render(
    <GameOver
      module={skipbo}
      view={view}
      players={players}
      host={0}
      onRematch={() => {}}
      onStartNow={() => {}}
      onLeave={() => {}}
      {...over}
      {...handlers}
    />,
  )
}

const view4 = gameOver4p.view as SkipboView
const players4 = ['Ada', 'Bo', 'Cy', 'Di'].map((name) => ({
  name,
  connected: true,
  away: false,
  ready: false,
}))

describe('GameOver', () => {
  it('shows one different award per player, with the stats table', () => {
    renderOver({ view: view4, players: players4 })
    const rows = screen.getAllByRole('listitem')
    expect(rows).toHaveLength(4)
    const titles = screen
      .getAllByTestId('award-title')
      .map((e) => e.textContent)
    expect(new Set(titles).size).toBe(4)
    expect(screen.getByRole('table')).toBeInTheDocument()
    // Discards are not marked: more is not better, and not worse either.
    const discards = screen.getByRole('row', { name: /Cards discarded/ })
    expect(discards.querySelector('.is-best')).toBeNull()
    // Winner first, tagged, and every player named in the table header.
    expect(rows[0]).toHaveTextContent(players4[view4.winner!].name)
    expect(rows[0]).toHaveTextContent('Winner')
    for (const p of players4)
      expect(
        screen.getByRole('columnheader', { name: p.name }),
      ).toBeInTheDocument()
  })

  it('does not mark a row where every player has the same value', () => {
    const same = {
      stats: view4.result!.stats.map((st) => ({ ...st, pilesCompleted: 1 })),
      awards: view4.result!.awards,
    }
    renderOver({ view: { ...view4, result: same }, players: players4 })
    const row = screen.getByRole('row', { name: /Build piles completed/ })
    expect(row.querySelector('.is-best')).toBeNull()
  })

  it('falls back to the stock list for a malformed result', () => {
    renderOver({ view: { ...view, result: {} as SkipboView['result'] } })
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
    expect(screen.getAllByRole('listitem')).toHaveLength(view.players.length)
  })

  it('falls back to the stock list when result entries are not objects', () => {
    const bad = {
      stats: [null, null],
      awards: [null, null],
    } as unknown as SkipboView['result']
    renderOver({ view: { ...view, result: bad } })
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
    expect(screen.getAllByRole('listitem')).toHaveLength(view.players.length)
  })

  it('falls back to the stock list when the server sends no result', () => {
    renderOver({ view: { ...view, result: null } })
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
    expect(screen.queryAllByTestId('award-title')).toHaveLength(0)
    expect(screen.getAllByRole('listitem')).toHaveLength(view.players.length)
  })

  it('announces the winner and lists final stock counts, closest first', () => {
    renderOver()
    expect(screen.getAllByRole('status')[0]).toHaveTextContent(
      `${players[view.winner!].name} wins!`,
    )
    const rows = screen.getAllByRole('listitem')
    expect(rows).toHaveLength(view.players.length)
    expect(rows[0]).toHaveTextContent(players[view.winner!].name)
    expect(rows[0]).toHaveTextContent('0')
  })

  it('names a non-classic ruleset, which the rematch keeps', () => {
    renderOver({ rules: { stock: 'quick', timer: 'off' } })
    expect(
      screen.getByText('Rules: Quick · 15 stock cards. A rematch keeps them.'),
    ).toBeInTheDocument()
  })

  it('says "You win!" to the winner', () => {
    renderOver({ view: { ...view, you: view.winner! } })
    expect(screen.getAllByRole('status')[0]).toHaveTextContent('You win!')
  })

  it('asks for a rematch or leaves', async () => {
    const onRematch = vi.fn()
    const onLeave = vi.fn()
    renderOver({}, { onRematch, onLeave })
    await userEvent.click(screen.getByRole('button', { name: 'Play again' }))
    await userEvent.click(screen.getByRole('button', { name: 'Leave room' }))
    expect(onRematch).toHaveBeenCalled()
    expect(onLeave).toHaveBeenCalled()
  })

  it('shows who is ready, waiting or away', () => {
    renderOver({
      view: view3,
      players: [
        { name: 'Ada', connected: true, away: false, ready: true },
        { name: 'Bo', connected: true, away: false, ready: false },
        { name: 'Cy', connected: false, away: true, ready: false },
      ],
    })
    const rows = screen.getAllByRole('listitem')
    const status = (name: string) =>
      rows.find((r) => r.textContent?.includes(name))!.textContent
    expect(status('Ada')).toContain('Ready')
    expect(status('Bo')).toContain('Waiting')
    expect(status('Cy')).toContain('Away')
    expect(screen.getByText('1 of 2 ready for another game')).toBeTruthy()
  })

  it('still waits for a player who dropped but holds their seat', () => {
    renderOver({
      view: view3,
      players: [
        { name: 'Ada', connected: true, away: false, ready: true },
        { name: 'Bo', connected: true, away: false, ready: true },
        { name: 'Cy', connected: false, away: false, ready: false },
      ],
    })
    expect(screen.getByText('2 of 3 ready for another game')).toBeTruthy()
    expect(screen.getByText('Reconnecting…')).toBeTruthy()
  })

  it('disables the button once you are ready', () => {
    renderOver({
      view: { ...view3, you: 1 },
      players: players.map((p, i) => ({ ...p, ready: i === 1 })),
    })
    expect(
      screen.getByRole('button', { name: 'Waiting for the others…' }),
    ).toBeDisabled()
  })

  it('lets only the host start without waiting, and only with 2 ready', async () => {
    const onStartNow = vi.fn()
    const two = players.map((p, i) => ({ ...p, ready: i < 2 }))
    const { unmount } = renderOver(
      { players: two, view: { ...view3, you: 1 } },
      { onStartNow },
    )
    expect(
      screen.queryByRole('button', { name: 'Start without waiting' }),
    ).toBeNull()
    unmount()

    const { unmount: u2 } = renderOver(
      { players: [players[0], ...two.slice(1)] },
      { onStartNow },
    )
    expect(
      screen.queryByRole('button', { name: 'Start without waiting' }),
    ).toBeNull() // only one ready
    u2()

    renderOver({ players: two, view: { ...view3, you: 0 } }, { onStartNow })
    await userEvent.click(
      screen.getByRole('button', { name: 'Start without waiting' }),
    )
    expect(onStartNow).toHaveBeenCalled()
  })
})

describe('GameScreen at the end of a game', () => {
  it('shows the game over screen and sends rematch', async () => {
    const room: Room = { ...(lobby.room as Room), phase: 'finished' }
    const { store, sent } = fakeStore({ room, view })
    render(
      <MemoryRouter>
        <GameContext.Provider value={store}>
          <GameScreen />
        </GameContext.Provider>
      </MemoryRouter>,
    )
    await userEvent.click(screen.getByRole('button', { name: 'Play again' }))
    expect(sent).toEqual([{ type: 'rematch' }])
  })
})
