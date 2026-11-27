import { useState } from 'react'
import { Icon } from '../components/Icon'
import { useGame, useGameStore } from '../net/context'
import { errorText } from '../net/errors'
import type { Room, RoomPlayer, RoomSettings } from '../protocol/types'
import {
  STOCK_PRESET_IDS,
  STOCK_PRESETS,
  describeRules,
} from '../components/rules'

function inviteLink(code: string, origin = location.origin): string {
  return `${origin}/r/${code}`
}

function presence(p: RoomPlayer) {
  if (p.connected) return { key: 'online', text: 'Connected' }
  if (p.away) return { key: 'away', text: 'Away' }
  return { key: 'grace', text: 'Disconnected' }
}

export interface LobbyProps {
  room: Room
  onStart: () => void
  onLeave: () => void
  /** Host only: choose the rules. Omit for a read-only lobby. */
  onSettings?: (settings: RoomSettings) => void
  error?: string
}

/** Pure lobby view: roster, invite link and the host-only start button. */
export function LobbyView({
  room,
  onStart,
  onLeave,
  onSettings,
  error,
}: LobbyProps) {
  const [copied, setCopied] = useState(false)
  const link = inviteLink(room.code)
  const isHost = room.you === room.host
  const enough = room.players.length >= room.minPlayers

  const copy = async () => {
    try {
      await navigator.clipboard.writeText(link)
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
    } catch {
      // No clipboard permission: the link is also shown in a selectable field.
    }
  }

  return (
    <main className="sb-screen">
      <section className="sb-panel sb-lobby" aria-label="Lobby">
        <h1 className="sb-wordmark sb-landing__title">Lobby</h1>
        <p className="sb-roomchip">
          <span>Room</span>
          <b data-testid="room-code">{room.code}</b>
        </p>

        <div className="sb-field">
          <label className="sb-label" htmlFor="invite">
            Invite link
          </label>
          <div className="sb-lobby__invite">
            <input
              id="invite"
              className="sb-input"
              readOnly
              value={link}
              onFocus={(e) => e.currentTarget.select()}
            />
            <button type="button" className="sb-btn" onClick={copy}>
              {copied ? 'Copied' : 'Copy'}
            </button>
          </div>
        </div>

        {isHost && onSettings ? (
          <fieldset className="sb-field sb-rules">
            <legend className="sb-label">Rules</legend>
            {STOCK_PRESET_IDS.map((id) => (
              <label key={id} className="sb-rules__option">
                <input
                  type="radio"
                  name="stock"
                  value={id}
                  checked={room.settings.stock === id}
                  onChange={() => onSettings({ ...room.settings, stock: id })}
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
                checked={room.settings.timer === '30s'}
                onChange={(e) =>
                  onSettings({
                    ...room.settings,
                    timer: e.target.checked ? '30s' : 'off',
                  })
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
          </fieldset>
        ) : (
          <p className="sb-help">Rules: {describeRules(room.settings)}</p>
        )}

        <h2 className="sb-label">
          Players ({room.players.length}/{room.maxPlayers})
        </h2>
        <ul className="sb-lobby__players">
          {room.players.map((p) => {
            const st = presence(p)
            return (
              <li key={p.seat} className="sb-lobby__player">
                <span
                  className={`sb-avatar sb-seat-${p.seat}`}
                  aria-hidden="true"
                >
                  {Array.from(p.name)[0]}
                </span>
                <span className="sb-lobby__name">
                  {p.name}
                  {p.seat === room.you && ' (you)'}
                  {p.seat === room.host && (
                    <span className="sb-meta"> · host</span>
                  )}
                </span>
                <span className={`sb-status sb-status--${st.key}`}>
                  {st.text}
                </span>
              </li>
            )
          })}
        </ul>

        {error && (
          <p className="sb-help sb-help--error" role="alert">
            <Icon name="alert" />
            {error}
          </p>
        )}

        {isHost ? (
          <button
            type="button"
            className="sb-btn sb-btn--primary sb-btn--block"
            disabled={!enough}
            onClick={onStart}
          >
            Start game
          </button>
        ) : (
          <p className="sb-help" role="status">
            Waiting for the host to start the game…
          </p>
        )}
        {isHost && !enough && (
          <p className="sb-help">
            Waiting for at least {room.minPlayers} players.
          </p>
        )}
        <button
          type="button"
          className="sb-btn sb-btn--ghost sb-btn--block"
          onClick={onLeave}
        >
          Leave room
        </button>
      </section>
    </main>
  )
}

export function Lobby({ room }: { room: Room }) {
  const store = useGameStore()
  const error = useGame((s) => s.error)
  return (
    <LobbyView
      room={room}
      error={error ? errorText(error.code, error.msg) : undefined}
      onStart={() => {
        store.dismissError()
        store.send({ type: 'start_game' })
      }}
      onSettings={(settings) => store.send({ type: 'set_settings', settings })}
      onLeave={() => store.leave()}
    />
  )
}
