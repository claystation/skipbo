import type { ComponentType } from 'react'
import type { GameEvent } from '../net/store'
import type {
  Award,
  GameId,
  GameView,
  Room,
  RoomSettings,
} from '../protocol/types'
import type { SoundCue } from '../sound/sounds'

/** How an award is shown: skill awards are gold, funny ones purple, fallbacks plain. */
export type AwardTone = 'skill' | 'funny' | 'plain'

export interface AwardText {
  title: string
  /** The number behind the title, as a short phrase. */
  reason: string
  tone: AwardTone
  /** Decorative; the title carries the meaning. */
  glyph: string
}

/** One player's numbers in the result of a finished game with view `V`. */
export type StatsOf<V extends GameView> = NonNullable<
  V['result']
>['stats'][number]

/** One row of the statistics table on the game-over screen. */
export interface RecapRow<S> {
  label: string
  get: (s: S) => number
  /** Mark the highest value. Off where more is not better or worse. */
  markMost?: boolean
}

/** Everything the shared screens need to know about one game. */
export interface GameModule<V extends GameView = GameView> {
  id: GameId
  /** Full name, for the page title and headings. */
  name: string
  /** One line under the name on the home page. */
  tagline: string
  /** Whether the home page offers this game. Unlisted games still resolve by id. */
  listed: boolean
  /**
   * The inside of the game's card on the home page, in the game's own colours
   * and type, name included. Decorative: the link around it carries the
   * accessible name. The page around it has the planet's tokens, so use only
   * tokens the planet theme leaves alone, or the game's own.
   */
  Card: ComponentType
  /** Decorative title block on the landing screen, backdrop included. Contains the h1. */
  Hero: ComponentType
  /** The live table. Reads events, reactions and errors from the store itself. */
  Table: ComponentType<{ view: V; room: Room }>
  /** The one cue for the events of a new snapshot, or null for silence. */
  soundsFor: (events: GameEvent[], you: number) => SoundCue | null
  /** The host's rule controls in the lobby. */
  LobbyRules: ComponentType<{
    settings: RoomSettings
    onChange: (patch: Partial<RoomSettings>) => void
  }>
  /** Optional help under the rules, shown to the host and guests alike. */
  LobbyHelp?: ComponentType
  /** The rules in one line. */
  describeRules: (s: RoomSettings) => string
  /** Short badge for rules that are not the defaults, or null. */
  rulesBadge: (s: RoomSettings) => string | null
  recap: {
    /** One sentence under "X wins!". */
    winnerLine: (v: V, winner: string, youWon: boolean) => string
    /** Best first. */
    standings: (v: V) => { seat: number; value: number }[]
    /** Label for `value` above. */
    standingLabel: string
    rows: RecapRow<StatsOf<V>>[]
    describeAward: (a: Award) => AwardText
  }
}
