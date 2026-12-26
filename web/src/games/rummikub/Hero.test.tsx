import { render, screen } from '@testing-library/react'
import axe from 'axe-core'
import { Conga } from './Conga'
import { Hero } from './Hero'
import { HomeCard } from './HomeCard'

describe('Rummikub Hero', () => {
  it('has the title as h1, the player count and an inviting line', () => {
    render(<Hero />)
    expect(screen.getByRole('heading', { level: 1 })).toHaveTextContent(
      'Clays Cijfer Polonaise',
    )
    expect(screen.getByText('2 to 4 players')).toBeInTheDocument()
    expect(screen.getByText(/empty your rack/)).toBeInTheDocument()
  })

  it('hides the conga line from screen readers', async () => {
    const { container } = render(<Hero />)
    expect(screen.queryByRole('img')).not.toBeInTheDocument()
    expect(container.querySelectorAll('.rk-dancer')).toHaveLength(8)
    const res = await axe.run(container, {
      rules: { region: { enabled: false } },
    })
    expect(res.violations).toEqual([])
  })
})

describe('Conga', () => {
  it('has one tile leading, without hands to put anywhere', () => {
    const { container } = render(<Conga tiles={[16, 104]} />)
    const [follower, leader] = container.querySelectorAll('.rk-dancer')
    expect(follower.querySelector('.rk-hand')).toBeInTheDocument()
    expect(leader.querySelector('.rk-hand')).not.toBeInTheDocument()
  })
})

describe('Rummikub HomeCard', () => {
  it('is decorative, names the game and carries its own tokens', () => {
    const { container } = render(<HomeCard />)
    const card = container.firstElementChild!
    expect(card).toHaveAttribute('aria-hidden', 'true')
    expect(card).toHaveClass('rk-tokens')
    expect(card).toHaveTextContent('Cijfer Polonaise')
  })
})
