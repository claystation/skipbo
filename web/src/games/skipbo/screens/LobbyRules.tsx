import type { RoomSettings } from '../../../protocol/types'
import { STOCK_PRESET_IDS, STOCK_PRESETS, stockOf } from '../components/rules'

/** The host's choices: how many stock cards, and whether turns are timed. */
export function LobbyRules({
  settings,
  onChange,
}: {
  settings: RoomSettings
  onChange: (patch: Partial<RoomSettings>) => void
}) {
  return (
    <>
      {STOCK_PRESET_IDS.map((id) => (
        <label key={id} className="sb-rules__option">
          <input
            type="radio"
            name="stock"
            value={id}
            checked={stockOf(settings) === id}
            onChange={() => onChange({ stock: id })}
          />
          <span>
            {STOCK_PRESETS[id].label}
            <span className="sb-meta">
              {' '}
              · {STOCK_PRESETS[id].cards} stock cards
            </span>
          </span>
        </label>
      ))}
      <label className="sb-rules__option">
        <input
          type="checkbox"
          checked={settings.timer === '30s'}
          onChange={(e) =>
            onChange({ timer: e.target.checked ? '30s' : 'off' })
          }
        />
        <span>
          Turn timer
          <span className="sb-meta">
            {' '}
            · 30 seconds, restarts after every card
          </span>
        </span>
      </label>
    </>
  )
}
