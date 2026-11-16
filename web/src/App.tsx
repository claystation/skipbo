import { Route, Routes } from 'react-router-dom'
import { Gallery } from './routes/Gallery'
import { Home } from './routes/Home'

export function App() {
  return (
    <Routes>
      <Route path="/" element={<Home />} />
      <Route path="/dev/gallery" element={<Gallery />} />
    </Routes>
  )
}
