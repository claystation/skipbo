import { errorText } from './errors'

describe('errorText', () => {
  it('makes a sentence of why a move was illegal', () => {
    expect(
      errorText(
        'illegal_move',
        'your first play must be worth at least 30 points',
      ),
    ).toBe('Your first play must be worth at least 30 points.')
  })

  it('has its own words for the other refusals of a move', () => {
    expect(errorText('not_your_turn', 'x')).toBe('It is not your turn.')
    expect(errorText('not_in_game', 'x')).toBe('No game is running.')
    expect(errorText('bad_request', 'x')).toMatch(/reload/i)
  })
})
