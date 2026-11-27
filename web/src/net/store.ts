import { useSyncExternalStore } from 'react'
import type {
  ClientMessage,
  ErrorCode,
  GameView,
  ReactionId,
  Room,
  ServerMessage,
} from '../protocol/types'
import { GameClient, type ConnectionStatus } from './client'

export interface Session {
  code: string
  token: string
  seat: number
}

export type GameEvent = Extract<ServerMessage, { type: 'event' }>

export interface ClientError {
  /** Distinguishes two identical errors in a row. */
  id: number
  code: ErrorCode
  msg: string
}

/** A quick reaction from a seat. Not part of any snapshot; `id` increases per reaction. */
export interface ShownReaction {
  id: number
  seat: number
  reaction: ReactionId
}

const MAX_REACTIONS = 20

// Mirrors the server's per-seat reaction limit (internal/room/react.go), so a
// burst of taps is dropped here instead of coming back as an error that would
// look like a refused move.
const REACT_BURST = 3
const REACT_PER_SECOND = 1

export interface State {
  status: ConnectionStatus
  session: Session | null
  room: Room | null
  view: GameView | null
  /** Events that led to `view`, in order. Replaced with every game_state. */
  events: GameEvent[]
  /** Increments with every game_state, so consumers can tell a new snapshot. */
  seq: number
  /** When the current turn ends, on this device's clock; null without a turn timer. */
  turnEndsAt: number | null
  /** Recent reactions, oldest first (capped). */
  reactions: ShownReaction[]
  error: ClientError | null
}

export const initialState: State = {
  status: 'connecting',
  session: null,
  room: null,
  view: null,
  events: [],
  seq: 0,
  turnEndsAt: null,
  reactions: [],
  error: null,
}

const SESSION_KEY = 'skipbo.session'

export function loadSession(storage: Pick<Storage, 'getItem'>): Session | null {
  try {
    const s = JSON.parse(storage.getItem(SESSION_KEY) ?? 'null')
    return s &&
      typeof s.code === 'string' &&
      typeof s.token === 'string' &&
      typeof s.seat === 'number'
      ? (s as Session)
      : null
  } catch {
    return null
  }
}

function saveSession(
  storage: Pick<Storage, 'setItem' | 'removeItem'>,
  s: Session | null,
) {
  try {
    if (s) storage.setItem(SESSION_KEY, JSON.stringify(s))
    else storage.removeItem(SESSION_KEY)
  } catch {
    // Private mode or a full quota: the game still works, only refresh-rejoin is lost.
  }
}

export interface GameStore {
  getState(): State
  subscribe(listener: () => void): () => void
  connect(): void
  disconnect(): void
  send(msg: ClientMessage): void
  /** Leaves the room and forgets the seat. */
  leave(): void
  dismissError(): void
}

export interface StoreOptions {
  url: string
  storage?: Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>
  createClient?: (
    opts: ConstructorParameters<typeof GameClient>[0],
  ) => Pick<GameClient, 'start' | 'stop' | 'send'>
}

export function createGameStore(opts: StoreOptions): GameStore {
  const storage = opts.storage ?? localStorage
  let state: State = { ...initialState, session: loadSession(storage) }
  let incoming: GameEvent[] = []
  let errorId = 0
  let reactionId = 0
  let reactTokens = REACT_BURST
  let reactAt = Date.now()
  const reactAllowed = () => {
    const now = Date.now()
    reactTokens = Math.min(
      REACT_BURST,
      reactTokens + ((now - reactAt) / 1000) * REACT_PER_SECOND,
    )
    reactAt = now
    if (reactTokens < 1) return false
    reactTokens--
    return true
  }
  const listeners = new Set<() => void>()

  const set = (patch: Partial<State>) => {
    state = { ...state, ...patch }
    listeners.forEach((l) => l())
  }

  const forget = (patch: Partial<State> = {}) => {
    saveSession(storage, null)
    incoming = []
    set({
      session: null,
      room: null,
      view: null,
      events: [],
      turnEndsAt: null,
      reactions: [],
      ...patch,
    })
  }

  const client = (opts.createClient ?? ((o) => new GameClient(o)))({
    url: opts.url,
    onStatus: (status) => set({ status }),
    onMessage: (msg) => {
      switch (msg.type) {
        case 'hello':
          incoming = [] // events from before a drop are not part of the next snapshot
          // A seat is held: resume it before the player sees anything else.
          if (state.session)
            client.send({
              type: 'rejoin',
              code: state.session.code,
              token: state.session.token,
            })
          break
        case 'joined': {
          const session = { code: msg.code, token: msg.token, seat: msg.seat }
          saveSession(storage, session)
          set({ session, error: null })
          break
        }
        case 'room_state': {
          // Back in the lobby, or straight into the next game of a rematch:
          // the finished game must not show (or be animated from) while the
          // next one is dealt.
          const fresh =
            msg.room.phase === 'lobby' ||
            (msg.room.phase === 'playing' && state.room?.phase === 'finished')
          if (fresh) incoming = []
          set(
            fresh
              ? { room: msg.room, view: null, events: [], turnEndsAt: null }
              : { room: msg.room },
          )
          break
        }
        case 'game_state':
          set({
            view: msg.view,
            events: incoming,
            seq: state.seq + 1,
            // Counted from now, not from the server's clock, so device clocks need not agree.
            turnEndsAt:
              msg.turnMs === undefined ? null : Date.now() + msg.turnMs,
          })
          incoming = []
          break
        case 'event':
          // A reaction stands alone: no game_state follows it, so it must not
          // wait in `incoming` and be replayed with the next snapshot.
          if (msg.kind === 'reaction') {
            if (msg.seat !== undefined && msg.reaction)
              set({
                reactions: [
                  ...state.reactions,
                  { id: ++reactionId, seat: msg.seat, reaction: msg.reaction },
                ].slice(-MAX_REACTIONS),
              })
          } else incoming.push(msg)
          break
        case 'error':
          // The seat is gone for good (room deleted, token expired).
          if (msg.code === 'bad_token' && state.session) forget()
          set({ error: { id: ++errorId, code: msg.code, msg: msg.msg } })
          break
      }
    },
  })

  return {
    getState: () => state,
    subscribe(l) {
      listeners.add(l)
      return () => listeners.delete(l)
    },
    connect: () => client.start(),
    disconnect: () => client.stop(),
    send: (msg) => {
      if (msg.type === 'react' && !reactAllowed()) return
      client.send(msg)
    },
    leave() {
      client.send({ type: 'leave' })
      forget({ error: null })
    },
    dismissError: () => set({ error: null }),
  }
}

export function useStore<T>(store: GameStore, select: (s: State) => T): T {
  return useSyncExternalStore(store.subscribe, () => select(store.getState()))
}
