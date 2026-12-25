import { act, fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { fixtures } from '../protocol/fixtures'
import type { SkipboView, ReactionId } from '../protocol/types'
import type { ShownReaction } from '../net/store'
import { GameTable } from '../games/skipbo/components/GameTable'
import { BUBBLE_MS } from './useReactionBubbles'

const msg = fixtures.game4p
if (msg.type !== 'game_state') throw new Error('fixture')
const view = msg.view as SkipboView // seat 0 is you; Bo, Cy and Dee are opponents
const players = ['Ada', 'Bo', 'Cy', 'Dee'].map((name) => ({
  name,
  connected: true,
  away: false,
}))

function table(items: ShownReaction[], show = true, onSend = vi.fn()) {
  const ui = (it: ShownReaction[], sh: boolean) => (
    <GameTable
      view={view}
      players={players}
      code="K7QWM"
      reactions={{ items: it, show: sh, onSend }}
    />
  )
  const r = render(ui(items, show))
  return {
    ...r,
    update: (it: ShownReaction[], sh = show) => r.rerender(ui(it, sh)),
    onSend,
  }
}

const bo = (id: number, reaction: ReactionId = 'wow'): ShownReaction => ({
  id,
  seat: 1,
  reaction,
})

describe('reactions on the table', () => {
  beforeEach(() => vi.useFakeTimers())
  afterEach(() => vi.useRealTimers())

  it('shows a new reaction by its sender, announces it, and removes it after a while', () => {
    const { update } = table([])
    act(() => update([bo(1, 'nice_one')]))
    const panel = screen.getByRole('region', { name: /^Bo,/ })
    expect(panel).toHaveTextContent('👍')
    expect(screen.getByText(/Bo:/)).toHaveTextContent('Bo: Nice one!')
    act(() => void vi.advanceTimersByTime(BUBBLE_MS + 10))
    expect(panel).not.toHaveTextContent('👍')
  })

  it('does not replay reactions that were already there when the table appeared', () => {
    table([bo(5)])
    expect(screen.getByRole('region', { name: /^Bo,/ })).not.toHaveTextContent(
      '😱',
    )
  })

  it('shows nothing when reactions are switched off', () => {
    const { update } = table([], false)
    act(() => update([bo(1)], false))
    expect(screen.getByRole('region', { name: /^Bo,/ })).not.toHaveTextContent(
      '😱',
    )
    expect(screen.queryByText(/Bo:/)).toBeNull()
  })

  it('a newer reaction from the same seat replaces the older one', () => {
    const { update } = table([])
    act(() => update([bo(1, 'clap')]))
    act(() => update([bo(1, 'clap'), bo(2, 'wow')]))
    const panel = screen.getByRole('region', { name: /^Bo,/ })
    expect(panel).toHaveTextContent('😱')
    expect(panel).not.toHaveTextContent('👏')
  })

  it('sends the chosen reaction from the picker and closes it', () => {
    const { onSend } = table([])
    fireEvent.click(screen.getByRole('button', { name: 'Send a reaction' }))
    fireEvent.click(screen.getByRole('button', { name: 'Hurry up!' }))
    expect(onSend).toHaveBeenCalledWith('hurry_up')
    expect(screen.queryByRole('group', { name: 'Reactions' })).toBeNull()
  })

  it('has no picker while reactions are switched off', () => {
    table([], false)
    expect(screen.queryByRole('button', { name: 'Send a reaction' })).toBeNull()
  })

  it('has no picker on a static table', () => {
    render(<GameTable view={view} players={players} code="K7QWM" />)
    expect(screen.queryByRole('button', { name: 'Send a reaction' })).toBeNull()
  })
})

describe('reaction picker keyboard', () => {
  it('closes with Escape', async () => {
    vi.useRealTimers()
    const user = userEvent.setup()
    table([])
    await user.click(screen.getByRole('button', { name: 'Send a reaction' }))
    await user.keyboard('{Escape}')
    expect(screen.queryByRole('group', { name: 'Reactions' })).toBeNull()
  })
})
