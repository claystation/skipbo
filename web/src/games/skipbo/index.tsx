import type { SkipboView } from '../../protocol/types'
import type { GameModule } from '../types'
import { describeRules, rulesBadge } from './components/rules'
import { Hero } from './screens/Hero'
import { HomeCard } from './screens/HomeCard'
import { LiveTable } from './screens/LiveTable'
import { LobbyRules } from './screens/LobbyRules'
import { recap } from './screens/recap'
import { soundsFor } from './sounds'

export const skipbo: GameModule<SkipboView> = {
  id: 'skipbo',
  name: 'Clays SkipBo Paradijs',
  tagline: 'The stacking race for 2 to 4 players',
  listed: true,
  Card: HomeCard,
  Hero,
  Table: LiveTable,
  soundsFor,
  LobbyRules,
  describeRules,
  rulesBadge,
  recap,
}
