import { useId, type ReactElement, type ReactNode } from 'react'

/** Things that stand on the planet, drawn upright on y = 0 (the ground), about 80 units tall. */
const PROPS: Record<string, ReactElement> = {
  cards: (
    <>
      <path className="pl-a" d="M-34 0 -20 -38 -12 -35 -26 3Z" />
      <path className="pl-b" d="M-6 3 -20 -35 -12 -38 2 0Z" />
      <path className="pl-a" d="M0 0 14 -38 22 -35 8 3Z" />
      <path className="pl-b" d="M28 3 14 -35 22 -38 36 0Z" />
      <path className="pl-a" d="M-26 -41H28V-36H-26Z" />
      <path className="pl-b" d="M-15 -41 -1 -79 7 -76 -7 -38Z" />
      <path className="pl-a" d="M13 -38 -1 -76 7 -79 21 -41Z" />
    </>
  ),
  tiles: (
    <>
      <rect className="pl-a" x="-40" y="-46" width="36" height="48" rx="7" />
      <circle className="pl-d" cx="-22" cy="-22" r="8" />
      <rect className="pl-a" x="0" y="-46" width="36" height="48" rx="7" />
      <path className="pl-c" d="M18 -33 28 -14H8Z" />
      <g transform="rotate(-8 -2 -70)">
        <rect className="pl-a" x="-20" y="-95" width="36" height="48" rx="7" />
        <path className="pl-e" d="M-2 -82 8 -71 -2 -60 -12 -71Z" />
      </g>
    </>
  ),
  pawn: (
    <>
      <path
        className="pl-c"
        d="M-24 3C-24 -14 -9 -20 -9 -44H9C9 -20 24 -14 24 3Z"
      />
      <rect className="pl-c" x="-15" y="-48" width="30" height="8" rx="4" />
      <circle className="pl-c" cx="0" cy="-62" r="18" />
      <circle className="pl-shine" cx="-6" cy="-68" r="5" />
    </>
  ),
  die: (
    <g transform="rotate(-6)">
      <rect className="pl-d" x="-26" y="-50" width="52" height="54" rx="11" />
      <circle className="pl-dot" cx="-12" cy="-36" r="5" />
      <circle className="pl-dot" cx="0" cy="-23" r="5" />
      <circle className="pl-dot" cx="12" cy="-10" r="5" />
    </g>
  ),
  flag: (
    <>
      <rect className="pl-a" x="-3" y="-92" width="6" height="96" rx="3" />
      <path className="pl-e" d="M3 -90 50 -73 3 -56Z" />
    </>
  ),
  tree: (
    <>
      <rect className="pl-trunk" x="-4" y="-40" width="8" height="44" rx="4" />
      <circle className="pl-leaf" cx="0" cy="-56" r="25" />
      <circle className="pl-shine" cx="-9" cy="-64" r="6" />
    </>
  ),
}

/** Evenly round the rim, so a few are always over the horizon as the planet turns. */
const RIM = [
  'tiles',
  'tree',
  'pawn',
  'cards',
  'tree',
  'die',
  'flag',
  'tiles',
  'tree',
  'die',
  'cards',
  'pawn',
  'tree',
  'tiles',
  'flag',
  'tree',
  'die',
  'cards',
]

/** A fixed sky: the same scattered stars on every visit (left %, top %, size px, brightness). */
const STARS = Array.from({ length: 90 }, (_, i) => {
  const r = (n: number) => {
    const x = Math.sin(i * 12.9898 + n * 78.233) * 43758.5453
    return x - Math.floor(x)
  }
  return {
    x: r(1) * 100,
    y: r(2) * 100,
    size: 1.5 + r(3) ** 3 * 3,
    glow: 0.35 + r(4) * 0.6,
  }
})

/** Fixed craters: angle on the planet, depth below the rim, size. */
const CRATERS = Array.from({ length: 27 }, (_, i) => ({
  angle: i * 13.33 + (i % 2) * 5,
  depth: 100 + ((i * 67) % 230),
  r: 14 + ((i * 29) % 30),
}))

/**
 * Night sky with the planet rising from below. The planet, with everything that
 * stands on it, turns very slowly; that is the page's only ambient motion.
 */
function Planet() {
  return (
    <div className="sb-planet" aria-hidden="true">
      <div className="sb-planet__stars">
        {STARS.map((s, i) => (
          <i
            key={i}
            style={{
              left: `${s.x}%`,
              top: `${s.y}%`,
              width: s.size,
              height: s.size,
              opacity: s.glow,
            }}
          />
        ))}
      </div>
      <div className="sb-planet__world">
        <div className="sb-planet__body" />
        <svg className="sb-planet__spin" viewBox="-900 -900 1800 1800">
          {CRATERS.map((c, i) => (
            <ellipse
              key={i}
              className="pl-crater"
              rx={c.r * 1.5}
              ry={c.r * 0.7}
              transform={`rotate(${c.angle}) translate(0 ${c.depth - 800})`}
            />
          ))}
          {RIM.map((kind, i) => (
            <g
              key={i}
              transform={`rotate(${(i * 360) / RIM.length - 30}) translate(0 -798)`}
            >
              {PROPS[kind]}
            </g>
          ))}
        </svg>
      </div>
    </div>
  )
}

/** The site's name, set along the curve of the planet. */
function Wordmark() {
  const id = useId()
  return (
    <h1 className="sb-planet__title">
      <span className="sb-vh">Clays Spellen Planeet</span>
      <svg viewBox="0 0 640 224" aria-hidden="true">
        <path id={`${id}-1`} d="M20 89A760 760 0 0 1 620 89" fill="none" />
        <path id={`${id}-2`} d="M-20 226A800 800 0 0 1 660 226" fill="none" />
        <text className="sb-planet__l1">
          <textPath href={`#${id}-1`} startOffset="50%">
            Clays Spellen
          </textPath>
        </text>
        <text className="sb-planet__l2">
          <textPath href={`#${id}-2`} startOffset="50%">
            Planeet
          </textPath>
        </text>
      </svg>
    </h1>
  )
}

/** The frame of the home and invite pages: sky, planet, wordmark, and the content on the planet. */
export function PlanetScene({ children }: { children: ReactNode }) {
  return (
    <main className="sb-planet-screen">
      <div className="sb-planet-screen__page">
        <Planet />
        <Wordmark />
        <div className="sb-planet-screen__ground">{children}</div>
      </div>
    </main>
  )
}
