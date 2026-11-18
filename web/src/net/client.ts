import type { ClientMessage, ServerMessage } from '../protocol/types'

export type ConnectionStatus = 'connecting' | 'open' | 'reconnecting'

export interface BackoffOptions {
  baseMs: number
  maxMs: number
}

export interface SocketLike {
  onopen: ((ev: unknown) => void) | null
  onmessage: ((ev: { data: unknown }) => void) | null
  onclose: ((ev: unknown) => void) | null
  send(data: string): void
  close(): void
}

export interface ClientOptions {
  url: string
  onMessage: (msg: ServerMessage) => void
  onStatus: (status: ConnectionStatus) => void
  /** Injectable for tests. */
  createSocket?: (url: string) => SocketLike
  backoff?: BackoffOptions
  random?: () => number
}

/** The delay before reconnect attempt `attempt` (0-based): exponential, capped, with jitter. */
export function backoffDelay(
  attempt: number,
  { baseMs, maxMs }: BackoffOptions,
  random: () => number,
): number {
  const ceiling = Math.min(maxMs, baseMs * 2 ** attempt)
  return Math.round(ceiling / 2 + (ceiling / 2) * random())
}

/**
 * A typed WebSocket that reconnects with exponential backoff. It knows nothing
 * about rooms: the store answers `hello` with a `rejoin` when it holds a seat.
 */
export class GameClient {
  private socket: SocketLike | null = null
  private timer: ReturnType<typeof setTimeout> | undefined
  private attempt = 0
  private stopped = true
  private everOpen = false
  private isOpen = false
  private readonly opts: ClientOptions
  private readonly backoff: BackoffOptions
  private readonly random: () => number
  private readonly createSocket: (url: string) => SocketLike

  constructor(opts: ClientOptions) {
    this.opts = opts
    this.backoff = opts.backoff ?? { baseMs: 500, maxMs: 10_000 }
    this.random = opts.random ?? Math.random
    this.createSocket =
      opts.createSocket ??
      ((url) => new WebSocket(url) as unknown as SocketLike)
  }

  start() {
    if (!this.stopped) return
    this.stopped = false
    this.open()
  }

  stop() {
    this.stopped = true
    this.isOpen = false
    clearTimeout(this.timer)
    const s = this.socket
    this.socket = null
    if (s) {
      s.onclose = null
      s.onmessage = null // a late frame must not reach the store after stop()
      s.close()
    }
  }

  /** Reports whether the message went out; nothing is queued while offline. */
  send(msg: ClientMessage): boolean {
    if (!this.socket || !this.isOpen) return false
    this.socket.send(JSON.stringify(msg))
    return true
  }

  private open() {
    this.opts.onStatus(this.everOpen ? 'reconnecting' : 'connecting')
    const s = this.createSocket(this.opts.url)
    this.socket = s
    s.onopen = () => {
      this.isOpen = true
      this.everOpen = true
    }
    s.onmessage = (ev) => {
      const msg = parse(ev.data)
      if (!msg) return
      if (msg.type === 'hello') {
        this.attempt = 0
        this.opts.onStatus('open')
      }
      this.opts.onMessage(msg)
    }
    s.onclose = () => {
      this.isOpen = false
      this.socket = null
      if (this.stopped) return
      this.opts.onStatus('reconnecting')
      const delay = backoffDelay(this.attempt++, this.backoff, this.random)
      this.timer = setTimeout(() => this.open(), delay)
    }
  }
}

function parse(data: unknown): ServerMessage | null {
  if (typeof data !== 'string') return null
  try {
    const msg: unknown = JSON.parse(data)
    return msg && typeof (msg as { type?: unknown }).type === 'string'
      ? (msg as ServerMessage)
      : null
  } catch {
    return null
  }
}

/** The WebSocket endpoint on the page's own origin. */
export function defaultUrl(loc: Pick<Location, 'protocol' | 'host'>): string {
  return `${loc.protocol === 'https:' ? 'wss' : 'ws'}://${loc.host}/ws`
}
