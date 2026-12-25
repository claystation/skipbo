import type { CSSProperties, ReactNode } from 'react'
import type { GameId } from '../protocol/types'
import { useReducedMotion, useSetting } from '../settings/settings'

export interface AppRootProps {
  /** Overrides the user's theme setting (the gallery pins one per frame). */
  theme?: 'dark' | 'light'
  /** Which game's look applies (`data-game`). Without one, the neutral 'planet' look. */
  game?: GameId | 'planet'
  /** Fixed size, used by the gallery. The app itself fills its parent. */
  width?: number
  height?: number
  children: ReactNode
}

/**
 * The design root: felt background and the container the layout queries run on.
 * It applies the user's theme and reduced-motion settings for everything inside.
 */
export function AppRoot({
  theme,
  game = 'planet',
  width,
  height,
  children,
}: AppRootProps) {
  const savedTheme = useSetting('theme')
  const reduced = useReducedMotion()
  const style: CSSProperties = {
    width: width ?? '100%',
    height: height ?? '100dvh',
  }
  return (
    <div
      className="sb-app"
      data-theme={theme ?? savedTheme}
      data-game={game}
      data-motion={reduced ? 'reduce' : undefined}
      style={style}
    >
      {children}
    </div>
  )
}
