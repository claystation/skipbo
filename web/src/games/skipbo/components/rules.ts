import type { RoomSettings, StockPreset } from '../../../protocol/types'

/** Player-facing names for the stock presets a host can choose. */
export const STOCK_PRESETS: Record<
  StockPreset,
  { label: string; cards: number }
> = {
  classic: { label: 'Classic', cards: 30 },
  quick: { label: 'Quick', cards: 15 },
}

export const STOCK_PRESET_IDS = Object.keys(STOCK_PRESETS) as StockPreset[]

/** The label of a preset; a preset this client does not know (added by a newer server) shows as its raw id. */
export function stockLabel(stock: string): string {
  return STOCK_PRESETS[stock as StockPreset]?.label ?? stock
}

export function describeStock(stock: string): string {
  const p = STOCK_PRESETS[stock as StockPreset]
  return p ? `${p.label} · ${p.cards} stock cards` : stockLabel(stock)
}

/** The stock preset of a room; a missing value (a game without stock, or an older server) is classic. */
export function stockOf(s: RoomSettings): StockPreset {
  return s.stock ?? 'classic'
}

/** One line for lobby and game-over text, e.g. "Quick · 15 stock cards · 30 s turn timer". */
export function describeRules(s: RoomSettings): string {
  return [
    describeStock(stockOf(s)),
    s.timer === '30s' ? '30 s turn timer' : null,
  ]
    .filter(Boolean)
    .join(' · ')
}

/** Short table badge for rules that are not the defaults, or null for the classic untimed game. */
export function rulesBadge(s: RoomSettings): string | null {
  const parts = [
    stockOf(s) === 'classic' ? null : stockLabel(stockOf(s)),
    s.timer === '30s' ? 'Timer' : null,
  ].filter(Boolean)
  return parts.length ? parts.join(' · ') : null
}
