import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import { App } from './App'
import { loadCardBacksWithRetry } from './games/skipbo/components/cardBacks'
import { defaultUrl } from './net/client'
import { GameProvider } from './net/GameProvider'
import { createGameStore } from './net/store'
import './styles/fonts.css'
import './styles/tokens.css'
import './styles/base.css'
import './styles/components.css'
import './styles/planet.css'
import './games/skipbo/skipbo.css'
import './games/rummikub/theme.css'
import './games/rummikub/rummikub.css'
import './games/rummikub/motion.css'
import './games/rummikub/hero.css'

void loadCardBacksWithRetry()

const store = createGameStore({ url: defaultUrl(location) })

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <BrowserRouter>
      <GameProvider store={store}>
        <App />
      </GameProvider>
    </BrowserRouter>
  </StrictMode>,
)
