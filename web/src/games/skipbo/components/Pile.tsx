import type { CSSProperties, ReactNode } from 'react'
import type { Card as CardValue } from '../../../protocol/types'
import { Card } from './Card'

export interface PileProps {
  /** Highlights a legal target. */
  legal?: boolean
  selected?: boolean
  disabled?: boolean
  onSelect?: () => void
  /** `data-source`: the top card can be picked up by dragging. */
  dragId?: string
  /** `data-target`: cards can be dropped here. */
  dropId?: string
  /** Plays the pile-complete flourish. */
  clearing?: boolean
}

/** More cards in a pile show more of the stack behind the top card. */
function depth(count: number) {
  return count >= 6 ? 3 : count >= 3 ? 2 : count >= 2 ? 1 : 0
}

interface PileBaseProps extends PileProps {
  kind: 'build' | 'stock' | 'discard' | 'draw'
  /** Top card; `undefined` for an empty pile, `null` for a face-down stack. */
  top: CardValue | null | undefined
  emptyHint?: string
  count?: number
  /** A face-down top card picks a new back image when this changes. */
  backKey?: unknown
  depthLevel: number
  aria: string
  caption?: ReactNode
  tag?: string
  /** Opponent sizes: no caption, smaller cards. */
  size?: 'sm' | 'xs'
  /** Height of the build meter, 0-12. */
  meter?: number
}

function Pile({
  kind,
  top,
  emptyHint,
  count,
  backKey,
  depthLevel,
  aria,
  caption,
  tag,
  size,
  meter,
  legal,
  selected,
  disabled,
  onSelect,
  dragId,
  dropId,
  clearing,
}: PileBaseProps) {
  const classes = ['sb-pile', `sb-pile--${kind}`]
  if (size) classes.push(`sb-pile--${size}`)
  if (depthLevel) classes.push(`sb-pile--depth-${depthLevel}`)
  if (top === undefined) classes.push('sb-pile--empty')
  if (top === null) classes.push('sb-pile--back-stack')
  if (selected) classes.push('is-selected')
  if (legal) classes.push('is-legal')
  if (clearing) classes.push('sb-pile--clearing', 'sb-pile--burst')
  if (disabled || !onSelect) classes.push('is-inert')
  const inner = (
    <>
      <Card value={top} size={size} emptyHint={emptyHint} backKey={backKey} />
      {count !== undefined && count > 0 && (
        <span
          className={`sb-pile__badge${size ? ' sb-pile__badge--sm' : ''}${count > 1 || kind !== 'discard' ? '' : ' is-hidden'}`}
        >
          {count}
        </span>
      )}
      {tag && <span className="sb-pile__tag">{tag}</span>}
      {clearing && <span className="sb-pile__burst" aria-hidden="true" />}
    </>
  )
  const pile = onSelect ? (
    <button
      type="button"
      className={classes.join(' ')}
      aria-label={aria}
      aria-pressed={kind === 'build' ? undefined : (selected ?? false)}
      aria-disabled={disabled || undefined}
      onClick={disabled ? undefined : onSelect}
      data-source={dragId}
      data-target={dropId}
      data-value={typeof top === 'number' ? top : undefined}
      data-legal={legal ? 'true' : undefined}
    >
      {inner}
    </button>
  ) : (
    <span
      className={classes.join(' ')}
      role="img"
      aria-label={aria}
      data-target={dropId}
      data-value={typeof top === 'number' ? top : undefined}
      data-legal={legal ? 'true' : undefined}
    >
      {inner}
    </span>
  )
  if (!caption) return pile
  const wrap =
    kind === 'build'
      ? 'sb-build sb-ctx-xl'
      : kind === 'draw'
        ? 'sb-draw sb-ctx-xl'
        : 'sb-discard'
  return (
    <div className={wrap}>
      {pile}
      {meter !== undefined && (
        <span
          className="sb-pile__meter"
          style={{ '--h': meter } as CSSProperties}
          aria-hidden="true"
        />
      )}
      <span className="sb-caption">{caption}</span>
    </div>
  )
}

/** A build pile; `height` is both its size and its top number (0 = empty). */
export function BuildPile({
  height,
  index,
  ...rest
}: Pick<
  PileProps,
  'legal' | 'disabled' | 'onSelect' | 'dropId' | 'clearing'
> & {
  height: number
  index: number
}) {
  return (
    <Pile
      {...rest}
      kind="build"
      top={height > 0 ? height : undefined}
      emptyHint="1"
      depthLevel={depth(height)}
      meter={height}
      aria={`Build pile ${index + 1}, ${
        height === 0
          ? 'empty, needs 1 or Skip-Bo'
          : `top card ${height}, needs ${height + 1} or Skip-Bo`
      }`}
      caption={`Next: ${height + 1}`}
      tag={rest.legal ? 'Play here' : undefined}
    />
  )
}

/** A discard pile, bottom to top; only the top card is shown. */
export function DiscardPile({
  cards,
  index,
  size,
  onInspect,
  ...rest
}: PileProps & {
  cards: CardValue[]
  index: number
  size?: 'xs'
  /** Opens the full pile via a View button. */
  onInspect?: () => void
}) {
  const top = cards.at(-1)
  return (
    <Pile
      {...rest}
      kind="discard"
      top={top}
      count={cards.length}
      depthLevel={depth(cards.length)}
      size={size}
      aria={
        size
          ? top === undefined
            ? 'Empty discard'
            : `Discard top ${top === 0 ? 'Skip-Bo' : top}, ${cards.length} cards`
          : `Your discard pile ${index + 1}${top === undefined ? ', empty' : `, top card ${top === 0 ? 'Skip-Bo' : top}, ${cards.length} cards`}`
      }
      caption={
        size ? undefined : (
          <>
            <span className="sb-caption__word">Discard </span>
            {index + 1}
            {onInspect && cards.length > 1 && (
              <button
                type="button"
                className="sb-pile__view"
                aria-label={`View all ${cards.length} cards in discard pile ${index + 1}`}
                onClick={onInspect}
              >
                View
              </button>
            )}
          </>
        )
      }
      tag={rest.legal ? 'Discard here' : undefined}
    />
  )
}

export function StockPile({
  count,
  top,
  size,
  ...rest
}: PileProps & { count: number; top: CardValue | null; size?: 'sm' }) {
  return (
    <Pile
      {...rest}
      kind="stock"
      top={top ?? undefined}
      emptyHint="0"
      count={size ? undefined : count}
      depthLevel={count > 10 ? 3 : count > 3 ? 2 : 0}
      size={size}
      aria={
        top === null
          ? 'Stock pile cleared'
          : `Stock pile, top card ${top === 0 ? 'Skip-Bo' : top}, ${count} cards left`
      }
      caption={size ? undefined : 'Stock'}
    />
  )
}

export function DrawPile({ count }: { count: number }) {
  return (
    <Pile
      kind="draw"
      backKey={count}
      top={count > 0 ? null : undefined}
      depthLevel={3}
      aria="Draw pile"
      caption={
        <>
          Draw pile <b className="sb-draw__count">{count}</b>
        </>
      }
    />
  )
}
