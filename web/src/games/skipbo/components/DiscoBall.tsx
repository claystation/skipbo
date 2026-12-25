import { useEffect, useRef } from 'react'
import { useReducedMotion } from '../../../settings/settings'

const LAT = 12
const LON = 20
const SIZE = 300

/** One mirror tile's fixed random value; drives its tint and when it glints. */
const seeds = Array.from({ length: LAT * LON }, (_, i) => {
  const x = Math.sin(i * 127.1 + 311.7) * 43758.5453
  return x - Math.floor(x)
})

function draw(c: CanvasRenderingContext2D, t: number) {
  const r = SIZE * 0.46
  const mid = SIZE / 2
  c.clearRect(0, 0, SIZE, SIZE)

  const base = c.createRadialGradient(
    mid - r * 0.3,
    mid - r * 0.3,
    r * 0.1,
    mid,
    mid,
    r,
  )
  base.addColorStop(0, '#6c5a90')
  base.addColorStop(1, '#1a1030')
  c.fillStyle = base
  c.beginPath()
  c.arc(mid, mid, r, 0, Math.PI * 2)
  c.fill()

  const rot = t * 0.0004
  for (let a = 0; a < LAT; a++) {
    const p0 = -Math.PI / 2 + (Math.PI * a) / LAT
    const p1 = -Math.PI / 2 + (Math.PI * (a + 1)) / LAT
    for (let b = 0; b < LON; b++) {
      const l0 = rot + (2 * Math.PI * b) / LON
      const l1 = rot + (2 * Math.PI * (b + 1)) / LON
      const lm = (l0 + l1) / 2
      const pm = (p0 + p1) / 2
      const nz = Math.cos(pm) * Math.cos(lm)
      if (nz <= 0.02) continue // back of the ball
      const nx = Math.cos(pm) * Math.sin(lm)
      const ny = Math.sin(pm)
      const seed = seeds[a * LON + b]
      const lit = Math.max(0, nx * -0.5 + ny * -0.55 + nz * 0.67)
      const glint = Math.pow((Math.sin(t * 0.003 + seed * 40) + 1) / 2, 6)
      const v = Math.min(1, 0.18 + lit * 0.6 + glint * 0.9)
      c.fillStyle =
        glint > 0.55
          ? `hsl(${200 + seed * 130},90%,${70 + glint * 25}%)`
          : `hsl(${250 + seed * 30},22%,${14 + v * 62}%)`
      c.beginPath()
      const corners: [number, number][] = [
        [p0, l0],
        [p0, l1],
        [p1, l1],
        [p1, l0],
      ]
      corners.forEach(([phi, lam], k) => {
        const x = mid + r * Math.cos(phi) * Math.sin(lam)
        const y = mid + r * Math.sin(phi)
        if (k === 0) c.moveTo(x, y)
        else c.lineTo(x, y)
      })
      c.closePath()
      c.fill()
      c.strokeStyle = 'rgba(10, 4, 20, 0.85)'
      c.lineWidth = 1
      c.stroke()
    }
  }

  const shine = c.createRadialGradient(
    mid - r * 0.35,
    mid - r * 0.4,
    1,
    mid - r * 0.35,
    mid - r * 0.4,
    r * 0.5,
  )
  shine.addColorStop(0, 'rgba(255, 255, 255, 0.55)')
  shine.addColorStop(1, 'rgba(255, 255, 255, 0)')
  c.fillStyle = shine
  c.beginPath()
  c.arc(mid, mid, r, 0, Math.PI * 2)
  c.fill()
}

/** Decorative rotating mirror ball on a cord. Still frame under reduced motion. */
export function DiscoBall() {
  const ref = useRef<HTMLCanvasElement>(null)
  const reduced = useReducedMotion()

  useEffect(() => {
    // jsdom (tests) has no canvas: getContext is missing or returns null.
    const ctx = ref.current?.getContext?.('2d')
    if (!ctx) return
    if (reduced) {
      draw(ctx, 1200)
      return
    }
    let raf = 0
    const loop = (t: number) => {
      draw(ctx, t)
      raf = requestAnimationFrame(loop)
    }
    raf = requestAnimationFrame(loop)
    return () => cancelAnimationFrame(raf)
  }, [reduced])

  return (
    <div className="sb-disco" aria-hidden="true">
      <span className="sb-disco__cord" />
      <canvas ref={ref} className="sb-disco__ball" width={SIZE} height={SIZE} />
    </div>
  )
}
