import type {
  RoomSettings,
  TilesPreset,
  TimerPreset,
} from '../../protocol/types'

/** Player-facing names for the tile presets a host can choose. */
export const TILES_PRESETS: Record<
  TilesPreset,
  { label: string; tiles: number }
> = {
  classic: { label: 'Classic', tiles: 14 },
  quick: { label: 'Quick', tiles: 10 },
}

export const TILES_PRESET_IDS = Object.keys(TILES_PRESETS) as TilesPreset[]

/** The timer values Rummikub allows; each lasts the whole turn. */
export const TIMERS: Partial<Record<TimerPreset, string>> = {
  off: 'Off',
  '60s': '1 minute',
  '120s': '2 minutes',
}

export const TIMER_IDS = Object.keys(TIMERS) as TimerPreset[]

const SHORT_TIMERS: Partial<Record<TimerPreset, string>> = {
  '60s': '1 min',
  '120s': '2 min',
}

/** The tile preset of a room; a missing value is classic. */
export function tilesOf(s: RoomSettings): TilesPreset {
  return s.tiles ?? 'classic'
}

/** A preset this client does not know (added by a newer server) shows as its raw id. */
export function tilesLabel(tiles: string): string {
  return TILES_PRESETS[tiles as TilesPreset]?.label ?? tiles
}

/** One line for lobby and game-over text, e.g. "Quick · 10 tiles · 1 min turn timer". */
export function describeRules(s: RoomSettings): string {
  const preset = TILES_PRESETS[tilesOf(s)]
  return [
    preset ? `${preset.label} · ${preset.tiles} tiles` : tilesOf(s),
    s.timer === 'off' ? null : `${SHORT_TIMERS[s.timer] ?? s.timer} turn timer`,
  ]
    .filter(Boolean)
    .join(' · ')
}

/** Short table badge for rules that are not the defaults, or null for the classic untimed game. */
export function rulesBadge(s: RoomSettings): string | null {
  const parts = [
    tilesOf(s) === 'classic' ? null : tilesLabel(tilesOf(s)),
    s.timer === 'off' ? null : 'Timer',
  ].filter(Boolean)
  return parts.length ? parts.join(' · ') : null
}
