import { Card } from '../components/Card'

/** Skip-Bo on the home page: green felt, brass and a small fan of cards. */
export function HomeCard() {
  return (
    <span className="sb-homecard" aria-hidden="true">
      <span className="sb-homecard__fan">
        <Card value={3} />
        <Card value={0} />
        <Card value={11} />
      </span>
      <span className="sb-homecard__text">
        <span className="sb-homecard__clays">Clays</span>
        <span className="sb-homecard__name">SkipBo Paradijs</span>
        <span className="sb-homecard__players">2 to 4 players</span>
      </span>
    </span>
  )
}
