import { describeRules, rulesBadge } from './rules'

describe('describeRules', () => {
  it.each([
    [{ timer: 'off' }, 'Classic · 14 tiles', null],
    [{ tiles: 'classic', timer: 'off' }, 'Classic · 14 tiles', null],
    [{ tiles: 'quick', timer: 'off' }, 'Quick · 10 tiles', 'Quick'],
    [
      { tiles: 'quick', timer: '60s' },
      'Quick · 10 tiles · 1 min turn timer',
      'Quick · Timer',
    ],
    [
      { tiles: 'classic', timer: '120s' },
      'Classic · 14 tiles · 2 min turn timer',
      'Timer',
    ],
  ] as const)('words %o', (settings, line, badge) => {
    expect(describeRules(settings)).toBe(line)
    expect(rulesBadge(settings)).toBe(badge)
  })

  it('shows values from a newer server as they are', () => {
    const s = { tiles: 'huge', timer: '300s' } as never
    expect(describeRules(s)).toBe('huge · 300s turn timer')
    expect(rulesBadge(s)).toBe('huge · Timer')
  })
})
