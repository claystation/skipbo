import type { CSSProperties, ReactNode } from 'react'

export interface AppRootProps {
  theme?: 'dark' | 'light'
  /** Fixed size, used by the gallery. The app itself fills its parent. */
  width?: number
  height?: number
  children: ReactNode
}

/** The design root: felt background and the container the layout queries run on. */
export function AppRoot({
  theme = 'dark',
  width,
  height,
  children,
}: AppRootProps) {
  const style: CSSProperties = {
    width: width ?? '100%',
    height: height ?? '100dvh',
  }
  return (
    <div className="sb-app" data-theme={theme} style={style}>
      {children}
    </div>
  )
}
