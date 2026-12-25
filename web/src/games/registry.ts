import type { GameId } from '../protocol/types'
import { skipbo } from './skipbo'
import type { GameModule } from './types'

/** Partial on purpose: the server may know a game before this page does. */
const modules: Partial<Record<GameId, GameModule>> = { skipbo }

export function moduleFor(id: GameId): GameModule | undefined {
  return modules[id]
}
