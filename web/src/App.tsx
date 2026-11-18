import { Route, Routes } from 'react-router-dom'
import { lazy, Suspense } from 'react'
import { Home } from './routes/Home'

// Dev-only: the dynamic import sits behind a constant `import.meta.env.DEV`
// check, so production builds drop the gallery and its chunk entirely.
const Gallery = import.meta.env.DEV
  ? lazy(() => import('./routes/Gallery').then((m) => ({ default: m.Gallery })))
  : null

export function App() {
  return (
    <Routes>
      <Route path="/" element={<Home />} />
      <Route path="/r/:code" element={<Home />} />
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
    </Routes>
  )
}
