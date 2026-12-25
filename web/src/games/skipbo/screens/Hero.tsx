import { DiscoBall } from '../components/DiscoBall'

/** Fixed sparkle layout (left %, top %, size px, colour, delay s, duration s). */
const GLITTER = Array.from({ length: 30 }, (_, i) => {
  const r = (n: number) => {
    const x = Math.sin(i * 12.9898 + n * 78.233) * 43758.5453
    return x - Math.floor(x)
  }
  return {
    left: r(1) * 100,
    top: r(2) * 100,
    size: 6 + r(3) * 9,
    tone: i % 4,
    delay: r(4) * 3,
    dur: 1.8 + r(5) * 2.4,
  }
})

/** The game-show stage: lights and glitter behind the page, and the wordmark. */
export function Hero() {
  return (
    <>
      <div className="sb-stage__backdrop" aria-hidden="true" />
      <div className="sb-stage__beams" aria-hidden="true" />
      <div className="sb-stage__glitter" aria-hidden="true">
        {GLITTER.map((g, i) => (
          <i
            key={i}
            data-tone={g.tone}
            style={{
              left: `${g.left}%`,
              top: `${g.top}%`,
              width: g.size,
              height: g.size,
              animationDelay: `${g.delay}s`,
              animationDuration: `${g.dur}s`,
            }}
          />
        ))}
      </div>
      <DiscoBall />
      <p className="sb-stage__live" aria-hidden="true">
        Live tonight
      </p>
      <h1 className="sb-show">
        <span className="sb-show__clays">Clays</span>{' '}
        <span className="sb-show__l1">SkipBo</span>{' '}
        <span className="sb-show__l2">Paradijs</span>
      </h1>
      <span className="sb-show__ribbon">2 to 4 players</span>
      <p className="sb-show__lede">Grab a seat and play with friends.</p>
    </>
  )
}
