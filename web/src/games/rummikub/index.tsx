import type { RummikubView } from '../../protocol/types'
import type { GameModule } from '../types'
import { Hero } from './Hero'
import { HomeCard } from './HomeCard'
import { LiveTable } from './LiveTable'
import { HowToPlay, LobbyRules } from './LobbyRules'
import { recap } from './recap'
import { describeRules, rulesBadge } from './rules'
import { soundsFor } from './sounds'

export const rummikub: GameModule<RummikubView> = {
  id: 'rummikub',
  name: 'Clays Cijfer Polonaise',
  tagline: 'Sets and runs for 2 to 4 players',
  listed: false,
  Card: HomeCard,
  Hero,
  Table: LiveTable,
  LobbyRules,
  LobbyHelp: HowToPlay,
  describeRules,
  rulesBadge,
  soundsFor,
  recap,
}
