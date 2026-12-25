import type { Card, ClientMessage, SkipboView } from '../../../protocol/types'

/** Where a card is picked up. */
export type Selection =
  | { kind: 'hand'; index: number }
  | { kind: 'stock' }
  | { kind: 'discard'; index: number }

/** Where a card is put down. */
export type Target =
  { kind: 'build'; index: number } | { kind: 'discard'; index: number }

/** Client-side hint only: the server decides. A wild (0) goes anywhere. */
export function canPlay(card: Card, buildHeight: number): boolean {
  return card === 0 || card === buildHeight + 1
}

/** The card a selection points at, or null if it no longer exists. */
export function cardAt(view: SkipboView, sel: Selection): Card | null {
  const me = view.players[view.you]
  switch (sel.kind) {
    case 'hand':
      return me.hand?.[sel.index] ?? null
    case 'stock':
      return me.stockTop
    case 'discard':
      return me.discard[sel.index]?.at(-1) ?? null
  }
}

export type Resolution = { send: ClientMessage } | { notice: string }

/** Turns "this card onto that pile" into a message, or a hint on why it won't work. */
export function resolveMove(
  view: SkipboView,
  sel: Selection,
  target: Target,
): Resolution {
  const card = cardAt(view, sel)
  if (card === null) return { notice: 'That card is not available.' }
  if (target.kind === 'build') {
    if (!canPlay(card, view.build[target.index] ?? 0))
      return {
        notice: `${card} can’t go on build pile ${target.index + 1}: it needs ${(view.build[target.index] ?? 0) + 1} or a Skip-Bo.`,
      }
    return {
      send: {
        type: 'move',
        move: { kind: 'play', from: sel, to: target.index },
      },
    }
  }
  if (sel.kind !== 'hand')
    return { notice: 'Only a card from your hand can be discarded.' }
  return {
    send: {
      type: 'move',
      move: { kind: 'discard', handIndex: sel.index, pile: target.index },
    },
  }
}

// ---- ids for data-source / data-target attributes, so drags can be resolved from the DOM ----

export function selectionId(s: Selection): string {
  return s.kind === 'stock' ? 'stock' : `${s.kind}:${s.index}`
}

export function targetId(t: Target): string {
  return `${t.kind}:${t.index}`
}

export function parseSelection(id: string | undefined): Selection | null {
  if (id === 'stock') return { kind: 'stock' }
  const m = /^(hand|discard):(\d+)$/.exec(id ?? '')
  return m ? { kind: m[1] as 'hand' | 'discard', index: Number(m[2]) } : null
}

export function parseTarget(id: string | undefined): Target | null {
  const m = /^(build|discard):(\d+)$/.exec(id ?? '')
  return m ? { kind: m[1] as 'build' | 'discard', index: Number(m[2]) } : null
}
