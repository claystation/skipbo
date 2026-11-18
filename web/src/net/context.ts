import { createContext, useContext } from 'react'
import type { ConnectionStatus } from './client'
import { useStore, type GameStore, type State } from './store'

export const GameContext = createContext<GameStore | null>(null)

export function useGameStore(): GameStore {
  const store = useContext(GameContext)
  if (!store) throw new Error('useGameStore needs a <GameProvider>')
  return store
}

/** Subscribes to a slice of the game state. */
export function useGame<T>(select: (s: State) => T): T {
  return useStore(useGameStore(), select)
}

/** Connection status for the "reconnecting…" UI. */
export function useConnectionStatus(): ConnectionStatus {
  return useGame((s) => s.status)
}
