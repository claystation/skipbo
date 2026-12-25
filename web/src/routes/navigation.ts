import { useCallback } from 'react'
import { useLocation, useNavigate } from 'react-router-dom'
import { moduleFor } from '../games/registry'
import type { GameModule } from '../games/types'
import { useGameStore } from '../net/context'

export const PLANET_TITLE = 'Clays Spellen Planeet'

/** The game module a path names (`/skipbo`), or undefined for any other path. */
export function gameOfPath(pathname: string): GameModule | undefined {
  const first = pathname.split('/')[1] ?? ''
  return moduleFor(first)
}

/**
 * Leaves the held room (or the stored seat) and goes to that game's page.
 * Without a known game, the home page. The one place a player leaves from,
 * so the lobby, the table, game over and "Start over" all behave alike.
 * Only a player's own leave navigates; a seat lost to an error stays on its page.
 */
export function useLeaveRoom(): () => void {
  const store = useGameStore()
  const navigate = useNavigate()
  const { pathname } = useLocation()
  return useCallback(() => {
    // A held room names its game; a stored seat being rejoined may be on a game's page.
    const game = store.getState().room?.game ?? gameOfPath(pathname)?.id
    store.leave()
    navigate(game && moduleFor(game) ? `/${game}` : '/')
  }, [store, navigate, pathname])
}
