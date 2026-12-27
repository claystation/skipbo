import { ReactionBubble } from '../../components/ReactionBubble'
import type {
  ReactionId,
  RoomPlayer,
  RummikubPlayerView,
} from '../../protocol/types'

/** The row of little backs stops here; the number stays exact. */
const MAX_BACKS = 14

export interface Opponent {
  seat: number
  player: Pick<RoomPlayer, 'name' | 'connected' | 'away'>
  view: RummikubPlayerView
  current?: boolean
  /** A reaction this player is showing right now. */
  bubble?: ReactionId
}

function status({ player, current }: Opponent) {
  if (player.away)
    return { key: 'away', long: 'Away · server plays', short: 'Away' }
  if (!player.connected)
    return { key: 'grace', long: 'Disconnected', short: 'Offline' }
  if (current) return { key: 'turn', long: 'Their turn', short: 'Turn' }
  return { key: 'online', long: 'Connected', short: 'Online' }
}

function OpponentCard(opponent: Opponent) {
  const { seat, player, view, current, bubble } = opponent
  const st = status(opponent)
  const count = `${view.rackCount} ${view.rackCount === 1 ? 'tile' : 'tiles'}`
  const opened = view.opened ? 'Opened' : 'Not opened'
  const classes = ['rk-opp']
  if (current) classes.push('is-turn')
  if (st.key === 'grace') classes.push('is-disconnected')
  if (st.key === 'away') classes.push('is-away')
  return (
    <section
      className={classes.join(' ')}
      data-seat={seat}
      aria-label={`${player.name}, ${st.long}, ${count}, ${opened.toLowerCase()}`}
    >
      {bubble && <ReactionBubble reaction={bubble} />}
      <header className="rk-opp__head">
        <span className={`sb-avatar sb-seat-${seat}`} aria-hidden="true">
          {Array.from(player.name)[0]}
        </span>
        <strong className="rk-opp__name">{player.name}</strong>
      </header>
      <div className="rk-opp__rack">
        <b className="rk-opp__count">{view.rackCount}</b>
        <span className="rk-opp__backs" aria-hidden="true">
          {Array.from(
            { length: Math.min(view.rackCount, MAX_BACKS) },
            (_, i) => (
              <i key={i} />
            ),
          )}
        </span>
      </div>
      <div className="rk-opp__chips">
        <span className={`sb-status sb-status--${st.key}`}>
          <span className="sb-status__long">{st.long}</span>
          <span className="sb-status__short">{st.short}</span>
        </span>
        <span className={`rk-opp__opened${view.opened ? ' is-open' : ''}`}>
          {opened}
        </span>
      </div>
    </section>
  )
}

/** Everyone else at the table, clockwise from your left. */
export function Opponents({ opponents }: { opponents: Opponent[] }) {
  return (
    <div className="rk-opps">
      {opponents.map((o) => (
        <OpponentCard key={o.seat} {...o} />
      ))}
    </div>
  )
}
