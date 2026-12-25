import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { Toast } from './Toast'
import { TurnIndicator } from './TurnIndicator'

describe('TurnIndicator and Toast', () => {
  it('words the turn', () => {
    render(<TurnIndicator mine={false} name="Bo" />)
    expect(screen.getByRole('status')).toHaveTextContent('Bo’s turn')
  })

  it('announces errors as alerts and can be dismissed', async () => {
    const onDismiss = vi.fn()
    render(
      <Toast
        tone="error"
        title="Illegal move"
        text="Room full"
        onDismiss={onDismiss}
      />,
    )
    expect(screen.getByRole('alert')).toHaveTextContent('Room full')
    await userEvent.click(screen.getByRole('button', { name: 'Dismiss' }))
    expect(onDismiss).toHaveBeenCalled()
  })
})
