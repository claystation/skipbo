import { Navigate, useParams } from 'react-router-dom'
import { AppRoot } from '../components/AppRoot'
import { moduleFor } from '../games/registry'
import { GameLanding } from '../screens/GameLanding'
import { SettingsButton } from '../settings/SettingsPanel'

/** `/:game`: the landing of a registered game; any other id goes home. */
export function GameRoute() {
  const { game = '' } = useParams()
  const module = moduleFor(game)
  if (!module) return <Navigate to="/" replace />
  return (
    <AppRoot game={module.id}>
      <SettingsButton />
      <GameLanding module={module} />
    </AppRoot>
  )
}
