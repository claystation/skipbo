import type { TileId } from '../../protocol/types'
import { Tile } from './Tile'

/** The blue run 4 to 10, led by a joker. */
const CONGA_LINE: TileId[] = [16, 17, 18, 19, 20, 21, 22, 104]

const FAR_ARM = 'M84 106Q112 108 141 82'
const NEAR_ARM = 'M70 130Q104 148 141 116'

/** A leg in striped tights with its shoe. */
function Leg({ d, x, y }: { d: string; x: number; y: number }) {
  return (
    <g className="rk-dancer__leg">
      <path className="rk-limb-line" d={d} />
      <path className="rk-leg-base" d={d} />
      <path className="rk-leg-stripes" d={d} />
      <ellipse className="rk-shoe" cx={x} cy={y} rx="17" ry="9" />
    </g>
  )
}

function Arm({ d }: { d: string }) {
  return (
    <>
      <path className="rk-limb-line" d={d} />
      <path className="rk-sleeve" d={d} />
    </>
  )
}

function Dancer({
  id,
  tone,
  leads,
}: {
  id: TileId
  tone: number
  leads: boolean
}) {
  return (
    <span className="rk-dancer" data-tone={tone}>
      <svg className="rk-dancer__behind" viewBox="0 0 100 244">
        <Leg d="M36 176L30 228" x={36} y={232} />
        <Leg d="M64 176L90 220" x={96} y={226} />
        {!leads && <Arm d={FAR_ARM} />}
      </svg>
      <Tile id={id} />
      <svg className="rk-dancer__front" viewBox="0 0 100 244">
        {leads ? (
          <>
            <path
              className="rk-feather"
              d="M52 30C46 8 62-6 82 0 68 6 66 18 62 32z"
            />
            <path className="rk-cap" d="M14 60C16 20 84 20 86 60z" />
            <path className="rk-cap-band" d="M12 60h76" />
            <path
              className="rk-limb-line"
              d="M84 128L128 120c24-2 22-30 4-26-10 4-6 16 4 12"
            />
            <path
              className="rk-blower"
              d="M84 128L128 120c24-2 22-30 4-26-10 4-6 16 4 12"
            />
          </>
        ) : (
          <>
            <path className="rk-hat" d="M29 58L50 8l21 50z" />
            <path className="rk-hat-stripes" d="M42 30l18 7M36 45l29 9" />
            <circle className="rk-pompon" cx="50" cy="8" r="8" />
            <Arm d={NEAR_ARM} />
            <circle className="rk-hand" cx="142" cy="81" r="9" />
            <circle className="rk-hand" cx="142" cy="115" r="9" />
          </>
        )}
      </svg>
    </span>
  )
}

/**
 * The polonaise: tiles in party hats, hands on the shoulders of the tile in
 * front. The last tile leads. Decorative only.
 */
export function Conga({
  tiles = CONGA_LINE,
  className,
}: {
  tiles?: TileId[]
  className?: string
}) {
  return (
    <span
      className={className ? `rk-conga ${className}` : 'rk-conga'}
      aria-hidden="true"
    >
      <span className="rk-conga__line">
        {tiles.map((id, i) => (
          <Dancer
            key={id}
            id={id}
            tone={i % 4}
            leads={i === tiles.length - 1}
          />
        ))}
      </span>
    </span>
  )
}
