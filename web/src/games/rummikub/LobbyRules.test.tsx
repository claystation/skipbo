import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { vi } from 'vitest'
import { rummikubFixtures } from '../../protocol/fixtures'
import type { Room, RoomSettings } from '../../protocol/types'
import { LobbyView } from '../../screens/Lobby'
import type { GameModule } from '../types'
import { HowToPlay, LobbyRules } from './LobbyRules'
import { describeRules, rulesBadge } from './rules'

const room = (rummikubFixtures.lobby as unknown as { room: Room }).room
// The module is not registered yet; the lobby only needs these parts.
const module = {
  LobbyRules,
  LobbyHelp: HowToPlay,
  describeRules,
  rulesBadge,
} as unknown as GameModule

function renderLobby(you: number) {
  return render(
    <LobbyView
      module={module}
      room={{ ...room, you }}
      onStart={() => {}}
      onLeave={() => {}}
      onSettings={() => {}}
    />,
  )
}

describe('LobbyRules', () => {
  it.each<[RoomSettings, RegExp, Partial<RoomSettings>]>([
    [{ tiles: 'quick', timer: 'off' }, /Classic/, { tiles: 'classic' }],
    [{ tiles: 'classic', timer: 'off' }, /Quick/, { tiles: 'quick' }],
    [{ tiles: 'quick', timer: '60s' }, /Off/, { timer: 'off' }],
    [{ tiles: 'quick', timer: 'off' }, /1 minute/, { timer: '60s' }],
    [{ tiles: 'quick', timer: 'off' }, /2 minutes/, { timer: '120s' }],
  ])('from %o sends only what %s changes', async (settings, name, patch) => {
    const onChange = vi.fn()
    render(<LobbyRules settings={settings} onChange={onChange} />)
    await userEvent.click(screen.getByRole('radio', { name }))
    expect(onChange.mock.calls).toEqual([[patch]])
  })

  it('checks the current rules, unknown ones included', () => {
    render(
      <LobbyRules
        settings={{ tiles: 'huge', timer: '300s' } as never}
        onChange={() => {}}
      />,
    )
    expect(screen.getByRole('radio', { name: 'huge' })).toBeChecked()
    expect(screen.getByRole('radio', { name: '300s' })).toBeChecked()
  })

  it('gives the host the controls and the closed help', () => {
    renderLobby(room.host)
    expect(screen.getByRole('radio', { name: /Quick/ })).toBeChecked()
    expect(screen.getByRole('radio', { name: '1 minute' })).toBeChecked()
    expect(screen.getByRole('group', { name: 'Rules' })).toBeInTheDocument()
    expect(
      screen.getByText('How to play').closest('details'),
    ).not.toHaveAttribute('open')
  })

  it('shows a guest the rules in one line and the help, without controls', () => {
    renderLobby(room.host + 1)
    expect(screen.queryByRole('radio')).toBeNull()
    expect(
      screen.getByText('Rules: Quick · 10 tiles · 1 min turn timer'),
    ).toBeInTheDocument()
    expect(screen.getByText('How to play')).toBeInTheDocument()
  })
})
