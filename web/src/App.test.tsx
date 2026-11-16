import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { App } from './App'

function renderAt(path: string) {
  render(
    <MemoryRouter initialEntries={[path]}>
      <App />
    </MemoryRouter>,
  )
}

describe('App routes', () => {
  it('renders the home placeholder', () => {
    renderAt('/')
    expect(screen.getByRole('heading', { name: 'Skip-Bo' })).toBeInTheDocument()
  })

  it('renders the gallery stub', () => {
    renderAt('/dev/gallery')
    expect(
      screen.getByRole('heading', { name: 'Dev gallery' }),
    ).toBeInTheDocument()
  })
})
