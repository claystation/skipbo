import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import type { ClientMessage, RummikubView, TileId } from '../../protocol/types'
import {
  check,
  draftOpeningPoints,
  moveTiles,
  startDraft,
  type Draft,
  type Target,
} from './draft'
import type { RummikubControls } from './RummikubTable'
import { evaluate } from './sets'
import { tileName } from './tiles'

/** What the first play must be worth. A testing server may accept less. */
export const OPENING_POINTS = 30

const DRAG_THRESHOLD = 6
const TOUCH_THRESHOLD = 8
/** How long "Draw and put your tiles back?" waits for the second tap. */
const CONFIRM_MS = 4000
/** Edge scrolling while dragging: width of the zone and pixels per frame. */
const EDGE = 44
const SPEED = 9

const LOCKED =
  'You cannot pick up tiles that were already on the table until you have made your first play.'
const STAYS = 'Only tiles you placed this turn can go back to your rack.'

interface State {
  /** The content of the snapshot the draft was made from. */
  key: string
  /** Oldest first; the last one is the draft as it is now. */
  history: Draft[]
  selected: TileId[]
  notice: string | null
  confirm: boolean
  /** For the live region; `n` tells two equal sentences apart. */
  say: { text: string; n: number }
  /** A tile to focus once it has been rendered in its new place. */
  focus: { id: TileId; n: number } | null
}

export interface Drag {
  tiles: TileId[]
  x: number
  y: number
}

export interface RummikubTurn extends RummikubControls {
  undo: () => void
  reset: () => void
  play: () => void
  draw: () => void
  pass: () => void
  /** Sent and not yet answered. */
  waiting: boolean
  canUndo: boolean
  /** How many tiles were placed this turn. */
  placed: number
  /** What the placed tiles count towards the opening; null once opened. */
  points: number | null
  /** The next draw or pass puts the placed tiles back. */
  confirm: boolean
  notice: string | null
  clearNotice: () => void
  announcement: { text: string; n: number }
  /** The tiles being dragged, where the drag started. */
  drag: Drag | null
}

function fresh(key: string, view: RummikubView): State {
  return {
    key,
    history: [startDraft(view)],
    selected: [],
    notice: null,
    confirm: false,
    say: { text: '', n: 0 },
    focus: null,
  }
}

function list(tiles: readonly TileId[]): string {
  const names = tiles.map(tileName)
  return names.length < 2
    ? (names[0] ?? '')
    : `${names.slice(0, -1).join(', ')} and ${names[names.length - 1]}`
}

/** What a move did, for the live region. */
function describeMove(moved: TileId[], next: Draft, to: Target): string {
  if (to.kind === 'rack')
    return `${list(moved)} ${moved.length > 1 ? 'are' : 'is'} back on your rack`
  const i = next.sets.findIndex((set) => set.includes(moved[0]))
  const valid = evaluate(next.sets[i]).kind !== 'invalid'
  const verb = to.kind === 'new' ? 'started' : 'added to'
  return `${list(moved)} ${verb} set ${i + 1}, ${valid ? 'valid' : 'not a set yet'}`
}

function draggedOver(x: number, y: number): HTMLElement | null {
  const el = document.elementFromPoint?.(x, y)
  return el?.closest<HTMLElement>('[data-target]') ?? null
}

function parseTarget(value: string | undefined): Target | null {
  if (value === 'new' || value === 'rack') return { kind: value }
  const set = /^set:(\d+)$/.exec(value ?? '')
  return set ? { kind: 'set', index: Number(set[1]) } : null
}

/** Scrolls `el` when the pointer is near its top or bottom edge. */
function edgeScroll(el: Element | null, x: number, y: number): boolean {
  if (!el) return false
  const r = el.getBoundingClientRect()
  if (x < r.left || x > r.right || y < r.top || y > r.bottom) return false
  const by = y < r.top + EDGE ? -SPEED : y > r.bottom - EDGE ? SPEED : 0
  if (!by) return false
  const before = el.scrollTop
  el.scrollTop += by
  return el.scrollTop !== before
}

/**
 * The turn as composed here: the draft, the selection and the undo history,
 * moved by tapping, keyboard or dragging. Nothing is sent until Play, Draw or
 * Pass, and the server decides.
 */
export function useRummikubControls(
  view: RummikubView,
  send: (msg: ClientMessage) => void,
  /** Changes when the server rejects a message, which ends the wait for a reply. */
  errorId: number | undefined,
): RummikubTurn {
  const me = view.players[view.you]
  const key = JSON.stringify([view.table, me?.rack ?? [], view.current])
  const [stored, setState] = useState(() => fresh(key, view))
  // A new snapshot with the same content keeps the draft; anything else drops it.
  const state = stored.key === key ? stored : fresh(key, view)
  if (stored !== state) setState(state)

  const mine = view.current === view.you && view.winner === null
  const opened = !!me?.opened
  const draft = state.history[state.history.length - 1]
  const onTable = new Set(view.table.flat())
  const oldSets = new Set(view.table.map((set) => set.join()))

  // After a message goes out, input is blocked until the next snapshot (a new
  // object, even with equal content) or an error. The ref stops a second send
  // within the same render.
  const [sent, setSent] = useState<{
    view: RummikubView
    errorId?: number
  } | null>(null)
  const inflight = useRef(sent)
  // The last error seen, kept after it is dismissed: dismissing one is neither
  // an answer nor a reason to wait again.
  const [lastError, setLastError] = useState(errorId)
  if (errorId !== undefined && errorId !== lastError) setLastError(errorId)
  const unanswered = (m: typeof sent) =>
    m?.view === view && m.errorId === lastError
  const waiting = unanswered(sent)

  const [drag, setDrag] = useState<Drag | null>(null)
  const stop = useRef<(() => void) | null>(null)
  const suppressClick = useRef(false)

  const blocked = () => !mine || unanswered(inflight.current)

  const update = (patch: Partial<State>) =>
    setState((s) => ({ ...s, notice: null, confirm: false, ...patch }))
  const said = (text: string) => ({ text, n: state.say.n + 1 })
  const focusOn = (id: TileId) => ({ id, n: (state.focus?.n ?? 0) + 1 })

  const locked = (tiles: readonly TileId[]) =>
    !opened && tiles.some((t) => onTable.has(t))

  const move = (tiles: TileId[], to: Target) => {
    if (blocked()) return
    if (locked(tiles)) return update({ selected: [], notice: LOCKED })
    const next = moveTiles(draft, tiles, to)
    if (next === draft) {
      const inSets = draft.sets.flat()
      const stuck = to.kind === 'rack' && tiles.some((t) => inSets.includes(t))
      return update({ selected: [], notice: stuck ? STAYS : null })
    }
    // What really went somewhere: not tiles that were in the target already.
    const target = to.kind === 'set' ? draft.sets[to.index] : undefined
    const moved = tiles.filter((t) =>
      to.kind === 'rack' ? !draft.rack.includes(t) : !target?.includes(t),
    )
    const went =
      to.kind === 'rack' ? moved.filter((t) => next.rack.includes(t)) : moved
    update({
      history: [...state.history, next],
      selected: [],
      say: said(describeMove(went, next, to)),
      focus: focusOn(went[0]),
    })
  }

  const onToggle = (id: TileId) => {
    if (suppressClick.current || blocked()) return
    const { selected } = state
    if (selected.includes(id))
      return update({ selected: selected.filter((t) => t !== id) })
    // With only rack tiles picked up, any tile of a set stands for the set:
    // the empty space in it is too small to hit on a phone.
    const index = draft.sets.findIndex((set) => set.includes(id))
    if (
      index >= 0 &&
      selected.length > 0 &&
      selected.every((t) => draft.rack.includes(t))
    )
      return move(selected, { kind: 'set', index })
    if (locked([id])) return update({ notice: LOCKED })
    update({ selected: [...selected, id] })
  }

  const onMove = (to: Target) => {
    if (suppressClick.current || state.selected.length === 0) return
    move(state.selected, to)
  }

  const back = (history: Draft[], text: string) => {
    if (blocked() || state.history.length < 2) return
    update({ history, selected: [], say: said(text) })
  }
  const undo = () => back(state.history.slice(0, -1), 'Move undone')
  const reset = () => back(state.history.slice(0, 1), 'Your turn is reset')

  const post = (msg: ClientMessage) => {
    inflight.current = { view, errorId: lastError }
    setSent(inflight.current)
    send(msg)
  }

  const play = () => {
    if (blocked()) return
    const res = check(draft, view, OPENING_POINTS)
    // Too few points is only a warning here: the server may want less.
    if (!res.ok && res.code !== 'opening_points')
      return update({ selected: [], notice: res.reason })
    update({ selected: [] })
    post({ type: 'move', move: { kind: 'play', sets: draft.sets } })
  }

  const giveUp = (kind: 'draw' | 'pass') => {
    if (blocked()) return
    if (draft.placed.size > 0 && !state.confirm)
      return update({ confirm: true, selected: [] })
    update({ history: state.history.slice(0, 1), selected: [] })
    post({ type: 'move', move: { kind } })
  }

  // The drag listeners live on the window and outlast the render they began in.
  const latest = useRef({ move, key, blocked })
  useEffect(() => {
    latest.current = { move, key, blocked }
  })
  useEffect(() => () => stop.current?.(), [])

  useEffect(() => {
    if (!state.confirm) return
    const t = setTimeout(
      () => setState((s) => ({ ...s, confirm: false })),
      CONFIRM_MS,
    )
    return () => clearTimeout(t)
  }, [state.confirm])

  // Escape puts the tiles down again.
  const picked = state.selected
  useEffect(() => {
    if (picked.length === 0) return
    const onKey = (e: KeyboardEvent) => {
      if (e.key !== 'Escape') return
      // "New set" and "Put on rack" disappear with the selection.
      setState((s) => ({
        ...s,
        selected: [],
        focus: { id: picked[0], n: (s.focus?.n ?? 0) + 1 },
      }))
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [picked])

  // A moved tile is a new element: without this the focus would fall to the page.
  useLayoutEffect(() => {
    if (!state.focus) return
    document
      .querySelector<HTMLElement>(`.rk-table [data-tile="${state.focus.id}"]`)
      ?.focus()
  }, [state.focus])

  const onPointerDown = (e: React.PointerEvent) => {
    if (e.button !== 0 || e.isPrimary === false) return
    stop.current?.() // a drag whose end never arrived
    if (blocked()) return
    const source = (e.target as Element).closest<HTMLElement>(
      '[data-source][data-tile]',
    )
    if (!source) return
    const id = Number(source.dataset.tile)
    const tiles = state.selected.includes(id) ? state.selected : [id]
    const root = e.currentTarget
    const startKey = key
    const threshold =
      e.pointerType === 'touch' ? TOUCH_THRESHOLD : DRAG_THRESHOLD
    const start = { x: e.clientX, y: e.clientY }
    const at = { ...start }
    let dragging = false
    let over: HTMLElement | null = null
    let frame = 0

    const hover = () => {
      const next = draggedOver(at.x, at.y)
      if (next !== over) {
        over?.removeAttribute('data-over')
        next?.setAttribute('data-over', '')
        over = next
      }
    }
    const tick = () => {
      const scrolled =
        edgeScroll(root.querySelector('.rk-board__scroll'), at.x, at.y) ||
        edgeScroll(root, at.x, at.y)
      if (scrolled) hover()
      frame = requestAnimationFrame(tick)
    }
    const follow = () => {
      const el = document.querySelector<HTMLElement>('.rk-ghost')
      if (el) el.style.translate = `${at.x}px ${at.y}px`
    }
    const onMovePointer = (ev: PointerEvent) => {
      at.x = ev.clientX
      at.y = ev.clientY
      if (!dragging) {
        if (Math.hypot(at.x - start.x, at.y - start.y) < threshold) return
        if (locked(tiles)) {
          cleanup()
          swallowClick()
          return update({ selected: [], notice: LOCKED })
        }
        dragging = true
        update({ selected: tiles })
        setDrag({ tiles, ...at })
        frame = requestAnimationFrame(tick)
      }
      follow()
      hover()
    }
    // The click that follows a drag must not count as a tap.
    const swallowClick = () => {
      suppressClick.current = true
      window.addEventListener(
        'pointerup',
        () => setTimeout(() => (suppressClick.current = false), 0),
        { once: true },
      )
    }
    const end = (ev: PointerEvent) => {
      cleanup()
      if (!dragging) return
      suppressClick.current = true
      setTimeout(() => (suppressClick.current = false), 0)
      const now = latest.current
      if (now.key !== startKey || now.blocked()) return
      const target = parseTarget(
        draggedOver(ev.clientX, ev.clientY)?.dataset.target,
      )
      if (ev.type === 'pointerup' && target) now.move(tiles, target)
      else setState((s) => ({ ...s, selected: [] }))
    }
    const onKey = (ev: KeyboardEvent) => {
      if (ev.key !== 'Escape' || !dragging) return
      cleanup()
      swallowClick()
    }
    const cleanup = () => {
      window.removeEventListener('pointermove', onMovePointer)
      window.removeEventListener('pointerup', end)
      window.removeEventListener('pointercancel', end)
      window.removeEventListener('keydown', onKey)
      cancelAnimationFrame(frame)
      over?.removeAttribute('data-over')
      setDrag(null)
      stop.current = null
    }
    window.addEventListener('pointermove', onMovePointer)
    window.addEventListener('pointerup', end)
    window.addEventListener('pointercancel', end)
    window.addEventListener('keydown', onKey)
    stop.current = cleanup
  }

  const composing = mine && state.history.length > 1
  const selected = mine ? state.selected : []
  return {
    sets: draft.sets,
    rack: draft.rack,
    selected,
    fresh: draft.placed,
    setStates: draft.sets.map((set) =>
      !composing || oldSets.has(set.join())
        ? 'neutral'
        : evaluate(set).kind === 'invalid'
          ? 'invalid'
          : 'valid',
    ),
    targets: draft.sets.flatMap((set, index) => {
      if (selected.length === 0 || (!opened && oldSets.has(set.join())))
        return []
      const next = moveTiles(draft, selected, { kind: 'set', index })
      const fits =
        next !== draft &&
        next.sets.every(
          (s) =>
            !s.some((t) => selected.includes(t)) ||
            evaluate(s).kind !== 'invalid',
        )
      return fits ? [index] : []
    }),
    disabled: !mine,
    onToggle,
    onMove,
    onPointerDown,
    dragging: drag !== null,
    undo,
    reset,
    play,
    draw: () => giveUp('draw'),
    pass: () => giveUp('pass'),
    waiting,
    canUndo: composing,
    placed: draft.placed.size,
    points: opened ? null : draftOpeningPoints(draft, view),
    confirm: state.confirm,
    notice: state.notice,
    clearNotice: () => setState((s) => ({ ...s, notice: null })),
    announcement: state.say,
    drag,
  }
}
