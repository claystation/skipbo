import type { StockPreset } from '../protocol/types'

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
