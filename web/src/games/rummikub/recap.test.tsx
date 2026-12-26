import { render, screen, within } from '@testing-library/react'
import { rummikubFixtures } from '../../protocol/fixtures'
import type { RummikubView } from '../../protocol/types'
import { GameOver } from '../../screens/GameOver'
import type { GameModule } from '../types'
import { recap } from './recap'
import { rulesBadge } from './rules'

const viewOf = (key: string) =>
  (rummikubFixtures[key] as unknown as { view: RummikubView }).view
const over = viewOf('over')
const blocked = viewOf('blocked')
const names = ['Ada', 'Bo', 'Cy', 'Di']

function renderOver(view: RummikubView) {
  render(
    <GameOver
      module={{ recap, rulesBadge } as unknown as GameModule}
      view={view}
      players={view.players.map((_, i) => ({
        name: names[i],
        connected: true,
        away: false,
        ready: false,
      }))}
      host={0}
      onRematch={() => {}}
      onStartNow={() => {}}
      onLeave={() => {}}
    />,
  )
}

describe('recap', () => {
  it('words how the game was won', () => {
    expect(recap.winnerLine(over, 'Bo', false)).toBe(
      'Bo emptied the rack first.',
    )
    expect(recap.winnerLine(blocked, 'Bo', false)).toBe(
      'Nobody could play. Bo had the fewest points left.',
    )
    expect(recap.winnerLine(blocked, 'Bo', true)).toBe(
      'Nobody could play. You had the fewest points left.',
    )
  })

  it('ranks by score, highest first', () => {
    expect(recap.standings(over)).toEqual([
      { seat: 0, value: 32 },
      { seat: 3, value: -8 },
      { seat: 1, value: -12 },
      { seat: 2, value: -12 },
    ])
    expect(recap.standings(blocked).map((s) => s.seat)).toEqual([1, 0])
  })

  it('shows negative scores and leaves drawn and left unmarked', () => {
    renderOver(over)
    const row = (name: RegExp) => screen.getByRole('row', { name })
    expect(within(row(/^Score/)).getAllByRole('cell')[1]).toHaveTextContent(
      '-12',
    )
    expect(row(/^Tiles drawn/).querySelector('.is-best')).toBeNull()
    expect(row(/^Tiles left/).querySelector('.is-best')).toBeNull()
    expect(screen.getAllByTestId('award-title')).toHaveLength(4)
  })

  it('lays out a blocked game', () => {
    renderOver(blocked)
    expect(screen.getByRole('table')).toBeInTheDocument()
    expect(screen.getAllByRole('listitem')[0]).toHaveTextContent('Bo')
  })
})
