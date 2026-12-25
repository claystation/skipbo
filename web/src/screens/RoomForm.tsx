import { useId, useState, type FormEvent } from 'react'
import { Icon } from '../components/Icon'
import { useGame, useGameStore } from '../net/context'
import { errorText } from '../net/errors'
import type { GameId } from '../protocol/types'

const CODE_LENGTH = 5
const MAX_NAME = 20

export interface RoomFormProps {
  /** Filled in from an invite link, upper-cased and cut to the code length. */
  initialCode?: string
  /**
   * The game a new room plays. Given: an empty code creates a room. Omitted
   * (the home and invite pages, where no game is known yet): the form only joins.
   */
  game?: GameId
  /** Extra class for the form element (the game landing styles its own). */
  className?: string
}

/** Nickname and room code: create a room (when a game is given) or join one. */
export function RoomForm({ initialCode = '', game, className }: RoomFormProps) {
  const store = useGameStore()
  const online = useGame((s) => s.status === 'open')
  const error = useGame((s) => s.error)
  // Two forms on one page must not share ids.
  const uid = useId()
  const [name, setName] = useState('')
  const [code, setCode] = useState(
    initialCode.toUpperCase().slice(0, CODE_LENGTH),
  )
  const canCreate = game !== undefined
  const joining = code.length > 0
  const trimmed = name.trim()
  // Without a game the form cannot create, so an empty code leaves nothing to send.
  const ready = online && trimmed.length > 0 && (joining || canCreate)

  const submit = (e: FormEvent) => {
    e.preventDefault()
    if (!ready) return
    store.dismissError()
    store.send(
      joining
        ? { type: 'join_room', name: trimmed, code }
        : { type: 'create_room', name: trimmed, game },
    )
  }

  const nameError = error?.code === 'invalid_name'
  const nameId = `${uid}-name`
  const codeId = `${uid}-code`
  return (
    <form className={className} onSubmit={submit}>
      <div className="sb-field">
        <label className="sb-label" htmlFor={nameId}>
          Your nickname
        </label>
        <input
          id={nameId}
          className={`sb-input${nameError ? ' is-invalid' : ''}`}
          value={name}
          maxLength={MAX_NAME}
          autoComplete="nickname"
          placeholder="e.g. Ada"
          onChange={(e) => setName(e.target.value)}
        />
      </div>

      <div className="sb-field">
        <label className="sb-label" htmlFor={codeId}>
          Room code{' '}
          {canCreate && (
            <span className="sb-help">(leave empty to create)</span>
          )}
        </label>
        <input
          id={codeId}
          className="sb-input sb-input--code"
          value={code}
          maxLength={CODE_LENGTH}
          autoCapitalize="characters"
          autoComplete="off"
          spellCheck={false}
          placeholder="•••••"
          onChange={(e) => setCode(e.target.value.toUpperCase())}
        />
      </div>

      {error && (
        <p className="sb-help sb-help--error" role="alert">
          <Icon name="alert" />
          {errorText(error.code, error.msg)}
        </p>
      )}

      <button
        type="submit"
        className="sb-btn sb-btn--primary sb-btn--block"
        disabled={!ready}
      >
        {joining || !canCreate ? 'Join room' : 'Create room'}
      </button>
      {!online && (
        <p className="sb-help" role="status">
          Connecting to the server…
        </p>
      )}
    </form>
  )
}
