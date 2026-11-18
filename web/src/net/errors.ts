import type { ErrorCode } from '../protocol/types'

/** Player-facing wording for server errors; `msg` from the server is for logs. */
const messages: Partial<Record<ErrorCode, string>> = {
  room_not_found: 'No room with that code. Check it and try again.',
  room_full: 'That room is full (4 players).',
  game_started: 'That game has already started.',
  invalid_name:
    'Pick a nickname of 1–20 characters that nobody in the room uses.',
  not_enough_players: 'You need at least 2 players to start.',
  not_host: 'Only the host can start the game.',
  too_many_rooms: 'The server is busy right now. Try again in a minute.',
  server_busy: 'The server is busy right now. Try again in a minute.',
  rate_limited: 'Slow down a little.',
  bad_token: 'Your seat is gone. Join the room again.',
}

export function errorText(code: ErrorCode, fallback: string): string {
  return messages[code] ?? fallback
}
