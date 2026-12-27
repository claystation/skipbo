import { useCallback, useEffect, useRef, useState } from 'react'
import type { ClientMessage, SkipboView } from '../../../protocol/types'
import {
  canPlay,
  cardAt,
  parseSelection,
  parseTarget,
  resolveMove,
  type Selection,
  type Target,
} from './moves'

export interface Ghost {
  value: number
  x: number
  y: number
}

export interface TableControls {
  selection: Selection | null
  /** Per build pile: would the selected card be accepted there. */
  legalBuild: boolean[]
  /** A hand card is selected, so own discard piles are targets. */
  discarding: boolean
  /** Not your turn, or the game is over. */
  disabled: boolean
  /** Click on a card source: select it, or deselect when it already is. */
  select: (sel: Selection) => void
  /** Click on a pile that can receive the selected card. */
  drop: (target: Target) => void
  pass: () => void
  onPointerDown: (e: React.PointerEvent) => void
  ghost: Ghost | null
  /** Why the last attempt was refused locally. */
  notice: string | null
  clearNotice: () => void
}

const DRAG_THRESHOLD = 6

function same(a: Selection | null, b: Selection): boolean {
  return (
    !!a &&
    a.kind === b.kind &&
    (a as { index?: number }).index === (b as { index?: number }).index
  )
}

/**
 * Click-click and pointer-drag interaction (mouse, touch and pen via pointer
 * events). Both paths end in `resolveMove`, so they agree on what is legal.
 */
export function useTableControls(
  view: SkipboView,
  send: (msg: ClientMessage) => void,
  /** Changes when the server rejects a message, which ends the wait for a reply. */
  errorId: number | undefined,
): TableControls {
  // A pick belongs to the snapshot it was made on: any new game_state drops it,
  // so a stale hand index can never point at a different card.
  const [picked, setPicked] = useState<{
    sel: Selection
    view: SkipboView
  } | null>(null)
  const [notice, setNotice] = useState<string | null>(null)
  const [ghost, setGhost] = useState<Ghost | null>(null)
  const suppressClick = useRef(false)
  const stop = useRef<(() => void) | null>(null)

  const disabled = view.current !== view.you || view.winner !== null
  const selection =
    !disabled && picked?.view === view && cardAt(view, picked.sel) !== null
      ? picked.sel
      : null

  // Latest values for the window listeners installed during a drag.
  const latest = useRef({ view, send, disabled, errorId })
  useEffect(() => {
    latest.current = {
      view,
      send,
      disabled,
      // The last error seen, kept after it is dismissed: dismissing one is
      // neither an answer nor a reason to wait again.
      errorId: errorId ?? latest.current.errorId,
    }
  })
  // After a message goes out, hand indexes are stale until the next snapshot
  // (or an error) arrives: a second move now could play a different card.
  const inflight = useRef<{ view: SkipboView; errorId?: number } | null>(null)
  const waiting = () =>
    inflight.current?.view === latest.current.view &&
    inflight.current.errorId === latest.current.errorId
  useEffect(() => () => stop.current?.(), [])

  const perform = useCallback((sel: Selection, target: Target) => {
    const { view, send, errorId } = latest.current
    const res = resolveMove(view, sel, target)
    setPicked(null)
    if ('send' in res) {
      setNotice(null)
      inflight.current = { view, errorId }
      send(res.send)
    } else setNotice(res.notice)
  }, [])

  const select = (sel: Selection) => {
    if (suppressClick.current || disabled || waiting()) return
    setNotice(null)
    setPicked(same(selection, sel) ? null : { sel, view })
  }

  const drop = (target: Target) => {
    if (suppressClick.current || disabled || !selection || waiting()) return
    perform(selection, target)
  }

  // Escape puts the card back.
  useEffect(() => {
    if (!picked) return
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && setPicked(null)
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [picked])

  const onPointerDown = (e: React.PointerEvent) => {
    if (e.button !== 0 || latest.current.disabled || stop.current || waiting())
      return
    const sourceEl = (e.target as HTMLElement).closest<HTMLElement>(
      '[data-source]',
    )
    const sel = parseSelection(sourceEl?.dataset.source)
    if (!sel) return
    const value = cardAt(latest.current.view, sel)
    if (value === null) return
    const startX = e.clientX
    const startY = e.clientY
    let dragging = false

    const move = (ev: PointerEvent) => {
      if (
        !dragging &&
        Math.hypot(ev.clientX - startX, ev.clientY - startY) < DRAG_THRESHOLD
      )
        return
      if (!dragging) sourceEl?.setAttribute('data-dragging', '')
      dragging = true
      setGhost({ value, x: ev.clientX, y: ev.clientY })
    }
    const end = (ev: PointerEvent) => {
      cleanup()
      if (!dragging) return
      // The click that follows a drag must not toggle the selection.
      suppressClick.current = true
      setTimeout(() => (suppressClick.current = false), 0)
      const el = document.elementFromPoint(ev.clientX, ev.clientY)
      const target = parseTarget(
        el?.closest<HTMLElement>('[data-target]')?.dataset.target,
      )
      if (ev.type === 'pointerup' && target) perform(sel, target)
    }
    const cleanup = () => {
      window.removeEventListener('pointermove', move)
      window.removeEventListener('pointerup', end)
      window.removeEventListener('pointercancel', end)
      sourceEl?.removeAttribute('data-dragging')
      setGhost(null)
      stop.current = null
    }
    window.addEventListener('pointermove', move)
    window.addEventListener('pointerup', end)
    window.addEventListener('pointercancel', end)
    stop.current = cleanup
  }

  const card = selection ? cardAt(view, selection) : null
  return {
    selection,
    legalBuild: view.build.map((h) => card !== null && canPlay(card, h)),
    discarding: selection?.kind === 'hand',
    disabled,
    select,
    drop,
    pass: () => {
      if (waiting()) return
      inflight.current = { view, errorId: latest.current.errorId }
      send({ type: 'move', move: { kind: 'pass' } })
    },
    onPointerDown,
    ghost,
    notice,
    clearNotice: () => setNotice(null),
  }
}
