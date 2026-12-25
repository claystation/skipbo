import { render, screen } from '@testing-library/react'
import { vi } from 'vitest'
import { GameTable } from '../components/GameTable'
import game2p from '../../../protocol/fixtures/game-2p.json'
import type { SkipboView } from '../../../protocol/types'
import type { GameEvent } from '../../../net/store'
import { describeEvent } from './describe'

const view = game2p.view as SkipboView
const players = [
  { name: 'Ada', connected: true, away: false },
  { name: 'Bo', connected: true, away: false },
]
const ev = (e: Omit<GameEvent, 'type'>): GameEvent => ({ type: 'event', ...e })

describe('describeEvent', () => {
  const name = (s: number) => ['Ada', 'Bo'][s]
  it('speaks in second person for you and ignores unknown kinds', () => {
    expect(
      describeEvent(
        ev({ kind: 'card_played', seat: 0, pile: 1, card: 4 }),
        name,
        0,
      ),
    ).toBe('You played 4 on build pile 2')
    expect(
      describeEvent(
        ev({ kind: 'card_discarded', seat: 1, pile: 0, card: 0 }),
        name,
        0,
      ),
    ).toBe('Bo discarded a Skip-Bo on discard pile 1')
    expect(describeEvent(ev({ kind: 'turn_changed', seat: 0 }), name, 0)).toBe(
      'Your turn',
    )
    expect(
      describeEvent(ev({ kind: 'future_thing' as never }), name, 0),
    ).toBeNull()
  })
})

describe('table motion', () => {
  afterEach(() => vi.restoreAllMocks())

  it('announces events, shows the turn banner and the pile-complete burst', () => {
    const events = [
      ev({ kind: 'card_played', seat: 1, pile: 2, card: 12 }),
      ev({ kind: 'pile_cleared', pile: 2 }),
      ev({ kind: 'turn_changed', seat: view.you }),
    ]
    const { container } = render(
      <GameTable
        view={{ ...view, build: [0, 0, 0, 0] }}
        players={players}
        code="K7QWM"
        motion={{ events, seq: 1 }}
      />,
    )
    expect(screen.getByRole('log')).toHaveTextContent(
      'Bo played 12 on build pile 3. Build pile 3 is complete. Your turn',
    )
    expect(
      screen.getByText('Your turn', { selector: 'strong' }),
    ).toBeInTheDocument()
    const burst = container.querySelector('.sb-pile--burst')
    expect(burst).not.toBeNull()
    expect(burst).toHaveAccessibleName(/top card 12/)
  })

  it('stacks the turn banner and an error toast in one container', () => {
    const events = [ev({ kind: 'turn_changed', seat: view.you })]
    const { container } = render(
      <GameTable
        view={view}
        players={players}
        code="K7QWM"
        motion={{ events, seq: 1 }}
        problem={{ text: 'nope', onDismiss: () => {} }}
      />,
    )
    const boxes = container.querySelectorAll('.sb-toasts')
    expect(boxes).toHaveLength(1)
    expect(boxes[0].querySelectorAll('.sb-toast')).toHaveLength(2)
  })

  it('flies a card from the player to the pile when animation is available', () => {
    const animate = vi.fn(() => ({ cancel() {} }))
    Element.prototype.animate = animate as never
    const events = [ev({ kind: 'card_played', seat: 1, pile: 0, card: 1 })]
    render(
      <GameTable
        view={view}
        players={players}
        code="K7QWM"
        motion={{ events, seq: 1 }}
      />,
    )
    expect(animate).toHaveBeenCalledTimes(1)
    delete (Element.prototype as { animate?: unknown }).animate
  })

  it('skips flights under reduced motion but still announces', () => {
    window.matchMedia = vi.fn(() => ({
      matches: true,
      addEventListener: () => {},
      removeEventListener: () => {},
    })) as never
    const events = [ev({ kind: 'card_played', seat: 1, pile: 0, card: 1 })]
    const { container } = render(
      <GameTable
        view={view}
        players={players}
        code="K7QWM"
        motion={{ events, seq: 1 }}
      />,
    )
    expect(container.querySelector('.sb-flight')).toBeNull()
    expect(screen.getByRole('log')).toHaveTextContent('Bo played 1')
    delete (window as { matchMedia?: unknown }).matchMedia
  })
})
