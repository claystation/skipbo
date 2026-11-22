import type { ReactionId } from '../protocol/types'

/** Emoji and spoken label for each reaction the server accepts. */
export const REACTIONS: Record<ReactionId, { emoji: string; label: string }> = {
  clap: { emoji: '👏', label: 'Applause' },
  wow: { emoji: '😱', label: 'Wow' },
  upside_down: { emoji: '🙃', label: 'Oops' },
  nice_one: { emoji: '👍', label: 'Nice one!' },
  hurry_up: { emoji: '⏰', label: 'Hurry up!' },
}
