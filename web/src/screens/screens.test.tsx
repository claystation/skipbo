import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { vi } from 'vitest'
import { skipbo } from '../games/registry'
import { GameContext } from '../net/context'
import { fakeStore } from '../net/testing'
import type { State } from '../net/store'
import lobbyFixture from '../protocol/fixtures/lobby.json'
import type { Room } from '../protocol/types'
import { RoomForm } from './RoomForm'
import { LobbyView } from './Lobby'

/** A form for the Skip-Bo landing (creates or joins) unless `props` says otherwise. */
function renderForm(
  patch?: Partial<State>,
  props: { initialCode?: string; game?: 'skipbo' } = { game: 'skipbo' },
) {
  const { store, sent } = fakeStore(patch)
  render(
    <GameContext.Provider value={store}>
      <RoomForm {...props} />
    </GameContext.Provider>,
  )
  return sent
}

describe('RoomForm with a game', () => {
  it('creates a room of that game with the trimmed nickname', async () => {
    const sent = renderForm()
    await userEvent.type(screen.getByLabelText('Your nickname'), '  Ada ')
    await userEvent.click(screen.getByRole('button', { name: 'Create room' }))
    expect(sent).toEqual([
      { type: 'create_room', name: 'Ada', game: skipbo.id },
    ])
  })

  it('joins by an upper-cased code', async () => {
    const sent = renderForm()
    await userEvent.type(screen.getByLabelText('Your nickname'), 'Bo')
    await userEvent.type(screen.getByLabelText(/Room code/), 'ab3cd')
    await userEvent.click(screen.getByRole('button', { name: 'Join room' }))
    expect(sent).toEqual([{ type: 'join_room', name: 'Bo', code: 'AB3CD' }])
  })

  it('prefills the code from an invite link', () => {
    renderForm(undefined, { initialCode: 'xy7zz', game: 'skipbo' })
    expect(screen.getByLabelText(/Room code/)).toHaveValue('XY7ZZ')
  })

  it('needs a nickname and a connection', () => {
    renderForm({ status: 'reconnecting' })
    expect(screen.getByRole('button', { name: 'Create room' })).toBeDisabled()
    expect(screen.getByRole('status')).toHaveTextContent('Connecting')
  })

  it.each([
    ['room_full', /full/],
    ['game_started', /already started/],
    ['room_not_found', /No room/],
  ] as const)('explains %s', (code, text) => {
    renderForm({ error: { id: 1, code, msg: 'raw' } })
    expect(screen.getByRole('alert')).toHaveTextContent(text)
  })
})

describe('RoomForm without a game (join only)', () => {
  it('offers no create button and sends nothing without a code', async () => {
    const sent = renderForm(undefined, {})
    expect(
      screen.queryByRole('button', { name: 'Create room' }),
    ).not.toBeInTheDocument()
    await userEvent.type(screen.getByLabelText('Your nickname'), 'Bo')
    expect(screen.getByRole('button', { name: 'Join room' })).toBeDisabled()
    expect(sent).toEqual([])
  })

  it('joins with a nickname and a code', async () => {
    const sent = renderForm(undefined, {})
    await userEvent.type(screen.getByLabelText('Your nickname'), 'Bo')
    await userEvent.type(screen.getByLabelText(/Room code/), 'k7qwm')
    await userEvent.click(screen.getByRole('button', { name: 'Join room' }))
    expect(sent).toEqual([{ type: 'join_room', name: 'Bo', code: 'K7QWM' }])
  })
})

describe('LobbyView', () => {
  const room = lobbyFixture.room as Room
  const host = { ...room, you: room.host }

  it('lets only the host start, once there are enough players', async () => {
    const onStart = vi.fn()
    const { rerender } = render(
      <LobbyView
        module={skipbo}
        room={room}
        onStart={onStart}
        onLeave={() => {}}
      />,
    )
    expect(
      screen.queryByRole('button', { name: 'Start game' }),
    ).not.toBeInTheDocument()
    rerender(
      <LobbyView
        module={skipbo}
        room={host}
        onStart={onStart}
        onLeave={() => {}}
      />,
    )
    await userEvent.click(screen.getByRole('button', { name: 'Start game' }))
    expect(onStart).toHaveBeenCalled()
    rerender(
      <LobbyView
        module={skipbo}
        room={{ ...host, players: host.players.slice(0, 1) }}
        onStart={onStart}
        onLeave={() => {}}
      />,
    )
    expect(screen.getByRole('button', { name: 'Start game' })).toBeDisabled()
  })

  it('lets the host pick the game length and shows it read-only to guests', async () => {
    const onSettings = vi.fn()
    const { rerender } = render(
      <LobbyView
        module={skipbo}
        room={host}
        onStart={() => {}}
        onLeave={() => {}}
        onSettings={onSettings}
      />,
    )
    expect(screen.getByRole('radio', { name: /Quick/ })).toBeChecked()
    expect(screen.getByRole('checkbox', { name: /Turn timer/ })).toBeChecked()
    await userEvent.click(screen.getByRole('checkbox', { name: /Turn timer/ }))
    expect(onSettings).toHaveBeenCalledWith({ timer: 'off' })
    await userEvent.click(screen.getByRole('radio', { name: /Classic/ }))
    expect(onSettings).toHaveBeenCalledWith({ stock: 'classic' })

    rerender(
      <LobbyView
        module={skipbo}
        room={room}
        onStart={() => {}}
        onLeave={() => {}}
        onSettings={onSettings}
      />,
    )
    expect(screen.queryByRole('radio')).not.toBeInTheDocument()
    expect(
      screen.getByText('Rules: Quick · 15 stock cards · 30 s turn timer'),
    ).toBeVisible()
  })

  it('shows the roster and an invite link', () => {
    render(
      <LobbyView
        module={skipbo}
        room={room}
        onStart={() => {}}
        onLeave={() => {}}
      />,
    )
    expect(screen.getAllByRole('listitem')).toHaveLength(room.players.length)
    expect(screen.getByLabelText('Invite link')).toHaveValue(
      `${location.origin}/r/${room.code}`,
    )
  })
})
