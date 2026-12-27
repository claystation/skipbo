import type { GameView } from '../protocol/types'
import { rummikub as rummikubModule } from './rummikub'
import { skipbo as skipboModule } from './skipbo'
import type { GameModule } from './types'

/**
 * Widens a module to the type the shared screens take. This is the one cast of
 * its kind. It is safe because a module is always looked up by the id of the
 * game whose view it gets (see moduleFor), so it never receives another game's
 * view. Without the cast, a module for one view type is not assignable to
 * GameModule<GameView>: its props take the view contravariantly.
 */
function shared<V extends GameView>(m: GameModule<V>): GameModule {
  return m as unknown as GameModule
}

/** Skip-Bo as the shared screens take it. */
export const skipbo = shared(skipboModule)
export const rummikub = shared(rummikubModule)

/**
 * Every game this build of the page knows. A `Map`, so an id such as
 * `constructor` or `toString` from the URL never finds an Object prototype member.
 * Partial on purpose: the server may know a game before this page does.
 */
const modules = new Map<string, GameModule>(
  [skipbo, rummikub].map((m) => [m.id, m] as const),
)

/** The module for a game id, or undefined when this page has none. */
export function moduleFor(id: string): GameModule | undefined {
  return modules.get(id)
}

/** The games the home page offers, in registry order. */
export function listedModules(): GameModule[] {
  return [...modules.values()].filter((m) => m.listed)
}
