import type { RoomSettings } from '../../protocol/types'
import {
  TILES_PRESET_IDS,
  TILES_PRESETS,
  TIMER_IDS,
  TIMERS,
  tilesOf,
} from './rules'

/** The known ids, plus the current one if a newer server added it. */
function withCurrent<T extends string>(ids: T[], current: T): T[] {
  return ids.includes(current) ? ids : [...ids, current]
}

/** The host's choices: how many tiles to start with, and the turn timer. */
export function LobbyRules({
  settings,
  onChange,
}: {
  settings: RoomSettings
  onChange: (patch: Partial<RoomSettings>) => void
}) {
  const tiles = tilesOf(settings)
  return (
    <>
      <fieldset className="sb-rules">
        <legend className="sb-meta">Tiles</legend>
        {withCurrent(TILES_PRESET_IDS, tiles).map((id) => (
          <label key={id} className="sb-rules__option">
            <input
              type="radio"
              name="tiles"
              value={id}
              checked={tiles === id}
              onChange={() => onChange({ tiles: id })}
            />
            <span>
              {TILES_PRESETS[id]?.label ?? id}
              {TILES_PRESETS[id] && (
                <span className="sb-meta">
                  {' '}
                  · {TILES_PRESETS[id].tiles} tiles
                </span>
              )}
            </span>
          </label>
        ))}
      </fieldset>
      <fieldset className="sb-rules">
        <legend className="sb-meta">Turn timer, for the whole turn</legend>
        {withCurrent(TIMER_IDS, settings.timer).map((id) => (
          <label key={id} className="sb-rules__option">
            <input
              type="radio"
              name="timer"
              value={id}
              checked={settings.timer === id}
              onChange={() => onChange({ timer: id })}
            />
            <span>{TIMERS[id] ?? id}</span>
          </label>
        ))}
      </fieldset>
    </>
  )
}

/** The rules in short, closed by default; see docs/rummikub.md. */
export function HowToPlay() {
  return (
    <details className="sb-howto sb-help">
      <summary>How to play</summary>
      <ul>
        <li>
          A group is 3 or 4 tiles with the same number in different colours.
        </li>
        <li>
          A run is 3 or more tiles of one colour with consecutive numbers; 1 is
          always low.
        </li>
        <li>
          Your first play must be new sets from your own rack, worth at least 30
          points together.
        </li>
        <li>
          After that you may rearrange the table, as long as you add a tile,
          every tile stays on the table and every set is valid.
        </li>
        <li>
          Instead of playing you may draw one tile, which ends your turn. With
          an empty pool you may pass.
        </li>
        <li>A joker stands for any tile.</li>
        <li>
          The first to empty their rack wins. If the pool is empty and everyone
          passes, the fewest points on the rack wins.
        </li>
        <li>
          Losers score minus their rack points (when nobody could play, minus
          the difference with the winner), and the winner scores the total. A
          joker counts 30.
        </li>
      </ul>
    </details>
  )
}
