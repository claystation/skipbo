import { lazy, Suspense } from 'react'
import {
  Navigate,
  Route,
  Routes,
  useLocation,
  useParams,
} from 'react-router-dom'
import type { GameModule } from './games/types'
import { moduleFor } from './games/registry'
import { useGame } from './net/context'
import type { Room } from './protocol/types'
import { GameRoute } from './routes/GameRoute'
import { Home } from './routes/Home'
import { Join } from './routes/Join'
import { gameOfPath, PLANET_TITLE } from './routes/navigation'
import { SeatScreen } from './routes/SeatScreen'
import { useDocumentTitle } from './routes/useDocumentTitle'

// Dev-only: the dynamic import sits behind a constant `import.meta.env.DEV`
// check, so production builds drop the gallery and its chunk entirely.
const Gallery = import.meta.env.DEV
  ? lazy(() => import('./routes/Gallery').then((m) => ({ default: m.Gallery })))
  : null

/** The page title: the held game's name, else the game page's, else the planet's. */
function titleFor(
  room: Room | null,
  rejoining: boolean,
  pathGame: GameModule | undefined,
): string {
  if (room) return moduleFor(room.game)?.name ?? PLANET_TITLE
  if (!rejoining && pathGame) return pathGame.name
  return PLANET_TITLE
}

function JoinRoute() {
  const { code } = useParams()
  return <Join code={code} />
}

export function App() {
  const { pathname } = useLocation()
  const room = useGame((s) => s.room)
  const rejoining = useGame((s) => s.session !== null)
  useDocumentTitle(titleFor(room, rejoining, gameOfPath(pathname)))
  // A held seat shows on every path (the lobby, the table or "Rejoining").
  // The dev gallery renders from fixtures and stays reachable.
  const onGallery = Gallery !== null && pathname.startsWith('/dev/gallery')
  if ((room !== null || rejoining) && !onGallery) return <SeatScreen />
  return (
    <Routes>
      <Route path="/" element={<Home />} />
      <Route path="/r/:code" element={<JoinRoute />} />
      <Route path="/:game" element={<GameRoute />} />
      {Gallery && (
        <Route
          path="/dev/gallery"
          element={
            <Suspense fallback={null}>
              <Gallery />
            </Suspense>
          }
        />
      )}
      <Route path="*" element={<Navigate to="/" replace />} />
    </Routes>
  )
}
