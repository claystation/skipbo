import { Tile } from './Tile'

/** The tiles still to be drawn: only their number is known. */
export function Pool({ count }: { count: number }) {
  return (
    <div className="rk-pool">
      <span className="rk-pool__back" aria-hidden="true">
        <Tile id={null} size="sm" />
      </span>
      <b>{count}</b>
      <span>in the pool</span>
    </div>
  )
}
