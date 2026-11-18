import { useEffect, type ReactNode } from 'react'
import { GameContext } from './context'
import type { GameStore } from './store'

/** Connects the store for as long as it is mounted. */
export function GameProvider({
  store,
  children,
}: {
  store: GameStore
  children: ReactNode
}) {
  useEffect(() => {
    store.connect()
    return () => store.disconnect()
  }, [store])
  return <GameContext.Provider value={store}>{children}</GameContext.Provider>
}
