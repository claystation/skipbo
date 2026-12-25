import { skipbo } from './skipbo'
import type { GameModule } from './types'

/**
 * Every game this build of the page knows. A `Map`, so an id such as
 * `constructor` or `toString` from the URL never finds an Object prototype member.
 * Partial on purpose: the server may know a game before this page does.
 */
const modules = new Map<string, GameModule>(
  [skipbo].map((m) => [m.id, m] as const),
)

/** The module for a game id, or undefined when this page has none. */
export function moduleFor(id: string): GameModule | undefined {
  return modules.get(id)
}

/** The games the home page offers, in registry order. */
export function listedModules(): GameModule[] {
  return [...modules.values()].filter((m) => m.listed)
}
