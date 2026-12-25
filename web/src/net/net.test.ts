import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { backoffDelay, GameClient, type SocketLike } from './client'
import { createGameStore, loadSession, type GameStore } from './store'
import game2p from '../protocol/fixtures/game-2p.json'
import lobby from '../protocol/fixtures/lobby.json'
import rematch from '../protocol/fixtures/rematch.json'

class FakeSocket implements SocketLike {
  static all: FakeSocket[] = []
  onopen: SocketLike['onopen'] = null
  onmessage: SocketLike['onmessage'] = null
  onclose: SocketLike['onclose'] = null
  sent: unknown[] = []
  constructor() {
    FakeSocket.all.push(this)
  }
  send(data: string) {
    this.sent.push(JSON.parse(data))
  }
  close() {
    this.onclose?.({})
  }
  open() {
    this.onopen?.({})
    this.recv({ type: 'hello', version: 1 })
  }
  recv(msg: unknown) {
    this.onmessage?.({ data: JSON.stringify(msg) })
  }
  drop() {
    this.onclose?.({})
  }
}

const last = () => FakeSocket.all[FakeSocket.all.length - 1]

function memoryStorage(initial: Record<string, string> = {}) {
  const m = new Map(Object.entries(initial))
  return {
    getItem: (k: string) => m.get(k) ?? null,
    setItem: (k: string, v: string) => void m.set(k, v),
    removeItem: (k: string) => void m.delete(k),
  }
}

beforeEach(() => {
  FakeSocket.all = []
  vi.useFakeTimers()
})
afterEach(() => vi.useRealTimers())

describe('backoffDelay', () => {
  const b = { baseMs: 500, maxMs: 10_000 }
  it('grows exponentially, with jitter between half and full', () => {
    expect(backoffDelay(0, b, () => 1)).toBe(500)
    expect(backoffDelay(0, b, () => 0)).toBe(250)
    expect(backoffDelay(2, b, () => 1)).toBe(2000)
  })
  it('is capped', () => {
    expect(backoffDelay(30, b, () => 1)).toBe(10_000)
  })
})

describe('GameClient', () => {
  function make() {
    const status: string[] = []
    const client = new GameClient({
      url: 'ws://x/ws',
      onMessage: () => {},
      onStatus: (s) => status.push(s),
      createSocket: () => new FakeSocket(),
      random: () => 1,
    })
    return { client, status }
  }

  it('reconnects after a drop and backs off further on repeated failures', () => {
    const { client, status } = make()
    client.start()
    last().open()
    last().drop()
    expect(FakeSocket.all).toHaveLength(1)
    vi.advanceTimersByTime(500)
    expect(FakeSocket.all).toHaveLength(2)
    last().drop() // never opened: no hello, so the attempt counter is kept
    vi.advanceTimersByTime(999)
    expect(FakeSocket.all).toHaveLength(2)
    vi.advanceTimersByTime(1)
    expect(FakeSocket.all).toHaveLength(3)
    expect(status).toEqual([
      'connecting',
      'open',
      'reconnecting',
      'reconnecting',
      'reconnecting',
      'reconnecting',
    ])
  })

  it('does not send on a fresh socket after a stop/start cycle', () => {
    const { client } = make()
    client.start()
    last().open()
    client.stop()
    client.start()
    expect(client.send({ type: 'rematch' })).toBe(false)
  })

  it('does not send while offline and stops cleanly', () => {
    const { client } = make()
    client.start()
    expect(client.send({ type: 'rematch' })).toBe(false)
    last().open()
    expect(client.send({ type: 'rematch' })).toBe(true)
    client.stop()
    vi.advanceTimersByTime(60_000)
    expect(FakeSocket.all).toHaveLength(1)
  })
})

describe('game store', () => {
  let store: GameStore
  const storage = memoryStorage()

  function connect(s = storage) {
    store = createGameStore({
      url: 'ws://x/ws',
      storage: s,
      createClient: (o) =>
        new GameClient({
          ...o,
          createSocket: () => new FakeSocket(),
          random: () => 1,
        }),
    })
    store.connect()
    last().open()
  }

  it('stores the session from joined and resumes it after a dropped connection', () => {
    connect(memoryStorage())
    last().recv({ type: 'joined', code: 'ABCDE', token: 't0k', seat: 1 })
    last().recv(lobby)
    last().recv(game2p)
    expect(store.getState().room?.code).toBe(lobby.room.code)
    expect(store.getState().view).not.toBeNull()

    const first = last()
    first.drop()
    expect(store.getState().status).toBe('reconnecting')
    // The game stays on screen while reconnecting.
    expect(store.getState().view).not.toBeNull()

    vi.advanceTimersByTime(500)
    expect(last()).not.toBe(first)
    last().open()
    expect(store.getState().status).toBe('open')
    expect(last().sent).toEqual([
      { type: 'rejoin', code: 'ABCDE', token: 't0k' },
    ])
  })

  it('counts the turn clock from the moment a snapshot arrives', () => {
    connect(memoryStorage())
    const now = Date.now()
    last().recv({ ...game2p, turnMs: 24_000 })
    const at = store.getState().turnEndsAt
    expect(at).toBeGreaterThanOrEqual(now + 24_000)
    expect(at).toBeLessThan(now + 25_000)
    last().recv(game2p) // no turnMs: the room has no timer
    expect(store.getState().turnEndsAt).toBeNull()
  })

  it('keeps a reaction out of the events of the next snapshot', () => {
    connect(memoryStorage())
    last().recv({ type: 'event', kind: 'reaction', seat: 1, reaction: 'clap' })
    last().recv({ type: 'event', kind: 'turn_changed', seat: 1 })
    last().recv(game2p)
    expect(store.getState().events.map((e) => e.kind)).toEqual(['turn_changed'])
    expect(store.getState().reactions).toEqual([
      { id: 1, seat: 1, reaction: 'clap' },
    ])
  })

  it('drops reactions beyond the burst instead of provoking a rate-limit error', () => {
    connect(memoryStorage())
    for (let i = 0; i < 5; i++) store.send({ type: 'react', reaction: 'clap' })
    expect(last().sent).toHaveLength(3)
    vi.advanceTimersByTime(1100)
    store.send({ type: 'react', reaction: 'clap' })
    expect(last().sent).toHaveLength(4)
  })

  it('rejoins from localStorage after a page refresh', () => {
    const s = memoryStorage({
      'skipbo.session': JSON.stringify({
        code: 'QQQQQ',
        token: 'abc',
        seat: 0,
      }),
    })
    connect(s)
    expect(last().sent).toEqual([
      { type: 'rejoin', code: 'QQQQQ', token: 'abc' },
    ])
  })

  it('forgets the seat on bad_token', () => {
    const s = memoryStorage({
      'skipbo.session': JSON.stringify({
        code: 'QQQQQ',
        token: 'abc',
        seat: 0,
      }),
    })
    connect(s)
    last().recv({ type: 'error', code: 'bad_token', msg: 'gone' })
    expect(store.getState().session).toBeNull()
    expect(store.getState().error?.code).toBe('bad_token')
    expect(loadSession(s)).toBeNull()
  })

  it('hands the events that led to a snapshot to that snapshot', () => {
    connect(memoryStorage())
    last().recv({
      type: 'event',
      kind: 'card_played',
      seat: 0,
      pile: 1,
      card: 3,
    })
    last().recv({ type: 'event', kind: 'turn_changed', seat: 1 })
    last().recv(game2p)
    expect(store.getState().events.map((e) => e.kind)).toEqual([
      'card_played',
      'turn_changed',
    ])
    expect(store.getState().seq).toBe(1)
    last().recv(game2p)
    expect(store.getState().events).toEqual([])
  })

  it('drops the finished game when the room goes back to the lobby', () => {
    connect(memoryStorage())
    last().recv(game2p)
    expect(store.getState().view).not.toBeNull()
    last().recv(lobby)
    expect(store.getState().view).toBeNull()
    expect(store.getState().events).toEqual([])
  })

  it('keeps the finished game while players opt in, then drops it when the next game is dealt', () => {
    connect(memoryStorage())
    last().recv(rematch) // finished room, some players ready
    last().recv(game2p) // stands in for the finished game's snapshot
    last().recv({
      ...rematch,
      room: {
        ...rematch.room,
        players: rematch.room.players.map((p) => ({ ...p, ready: true })),
      },
    })
    expect(store.getState().view).not.toBeNull()
    last().recv({ ...rematch, room: { ...rematch.room, phase: 'playing' } })
    expect(store.getState().view).toBeNull()
    expect(store.getState().events).toEqual([])
  })

  it('leave clears the stored seat', () => {
    const s = memoryStorage()
    connect(s)
    last().recv({ type: 'joined', code: 'ABCDE', token: 't', seat: 0 })
    expect(loadSession(s)).not.toBeNull()
    store.leave()
    expect(last().sent).toContainEqual({ type: 'leave' })
    expect(loadSession(s)).toBeNull()
    expect(store.getState().room).toBeNull()
  })
})
