import type { GameModule } from '../types'
import { describeRules, rulesBadge } from './components/rules'
import { Hero } from './screens/Hero'
import { LiveTable } from './screens/LiveTable'
import { LobbyRules } from './screens/LobbyRules'
import { recap } from './screens/recap'

export const skipbo: GameModule = {
  id: 'skipbo',
  name: 'Clays SkipBo Paradijs',
  Hero,
  Table: LiveTable,
  LobbyRules,
  describeRules,
  rulesBadge,
  recap,
}
