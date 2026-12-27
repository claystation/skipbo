import { Conga } from './Conga'

/** The carnival: sunburst, the wordmark and the polonaise walking past. */
export function Hero() {
  return (
    <>
      <div className="rk-hero__rays" aria-hidden="true" />
      <div className="rk-hero">
        <h1 className="rk-hero__title">
          <span className="rk-hero__clays">Clays</span>{' '}
          <span className="rk-hero__big">Cijfer</span>{' '}
          <span className="rk-hero__big">Polonaise</span>
        </h1>
        <p className="rk-hero__ribbon">2 to 4 players</p>
        <p className="rk-hero__lede">
          Line up your numbers and empty your rack.
        </p>
      </div>
      <Conga className="rk-hero__conga" />
    </>
  )
}
