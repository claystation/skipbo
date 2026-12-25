import { useState, type FormEvent } from 'react'
import { DiscoBall } from '../games/skipbo/components/DiscoBall'
import { Icon } from '../components/Icon'
import { useGame, useGameStore } from '../net/context'
import { errorText } from '../net/errors'

const CODE_LENGTH = 5
const MAX_NAME = 20

/** Fixed sparkle layout (left %, top %, size px, colour, delay s, duration s). */
const GLITTER = Array.from({ length: 30 }, (_, i) => {
  const r = (n: number) => {
    const x = Math.sin(i * 12.9898 + n * 78.233) * 43758.5453
    return x - Math.floor(x)
  }
  return {
    left: r(1) * 100,
    top: r(2) * 100,
    size: 6 + r(3) * 9,
    tone: i % 4,
    delay: r(4) * 3,
    dur: 1.8 + r(5) * 2.4,
  }
})

/** Create a room, or join one by code. `initialCode` comes from an invite link. */
export function Landing({ initialCode = '' }: { initialCode?: string }) {
  const store = useGameStore()
  const online = useGame((s) => s.status === 'open')
  const error = useGame((s) => s.error)
  const [name, setName] = useState('')
  const [code, setCode] = useState(
    initialCode.toUpperCase().slice(0, CODE_LENGTH),
  )
  const joining = code.length > 0
  const trimmed = name.trim()
  const ready = online && trimmed.length > 0

  const submit = (e: FormEvent) => {
    e.preventDefault()
    if (!ready) return
    store.dismissError()
    store.send(
      joining
        ? { type: 'join_room', name: trimmed, code }
        : { type: 'create_room', name: trimmed },
    )
  }

  const nameError = error?.code === 'invalid_name'
  return (
    <main className="sb-screen sb-stage">
      <div className="sb-stage__beams" aria-hidden="true" />
      <div className="sb-stage__glitter" aria-hidden="true">
        {GLITTER.map((g, i) => (
          <i
            key={i}
            data-tone={g.tone}
            style={{
              left: `${g.left}%`,
              top: `${g.top}%`,
              width: g.size,
              height: g.size,
              animationDelay: `${g.delay}s`,
              animationDuration: `${g.dur}s`,
            }}
          />
        ))}
      </div>
      <div className="sb-stage__col">
        <DiscoBall />
        <p className="sb-stage__live" aria-hidden="true">
          Live tonight
        </p>
        <h1 className="sb-show">
          <span className="sb-show__clays">Clays</span>{' '}
          <span className="sb-show__l1">SkipBo</span>{' '}
          <span className="sb-show__l2">Paradijs</span>
        </h1>
        <span className="sb-show__ribbon">2 to 4 players</span>
        <p className="sb-show__lede">Grab a seat and play with friends.</p>

        <div className="sb-stage__ring">
          <form className="sb-stage__form" onSubmit={submit}>
            <div className="sb-field">
              <label className="sb-label" htmlFor="name">
                Your nickname
              </label>
              <input
                id="name"
                className={`sb-input${nameError ? ' is-invalid' : ''}`}
                value={name}
                maxLength={MAX_NAME}
                autoComplete="nickname"
                placeholder="e.g. Ada"
                onChange={(e) => setName(e.target.value)}
              />
            </div>

            <div className="sb-field">
              <label className="sb-label" htmlFor="code">
                Room code{' '}
                <span className="sb-help">(leave empty to create)</span>
              </label>
              <input
                id="code"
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
              {joining ? 'Join room' : 'Create room'}
            </button>
            {!online && (
              <p className="sb-help" role="status">
                Connecting to the server…
              </p>
            )}
          </form>
        </div>
      </div>
    </main>
  )
}
