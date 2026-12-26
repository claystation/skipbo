import { Fragment, useState, type ReactNode } from 'react'
import './gallery.css'
import {
  RummikubSpecimens,
  RummikubRacks,
  RummikubTables,
} from './rummikubGallery'
import { AppRoot } from '../components/AppRoot'
import { skipbo } from '../games/registry'
import { Card } from '../games/skipbo/components/Card'
import { DiscoBall } from '../games/skipbo/components/DiscoBall'
import { GameTable } from '../games/skipbo/components/GameTable'
import { Hand } from '../games/skipbo/components/Hand'
import { OpponentPanel } from '../games/skipbo/components/OpponentPanel'
import {
  BuildPile,
  DiscardPile,
  DrawPile,
  StockPile,
} from '../games/skipbo/components/Pile'
import { Toast } from '../components/Toast'
import { TurnIndicator } from '../components/TurnIndicator'
import { TurnClock } from '../components/TurnClock'
import { ReactionBubble } from '../components/ReactionBubble'
import { ReactionPicker } from '../components/ReactionPicker'
import { Icon } from '../components/Icon'
import { SettingsButton } from '../settings/SettingsPanel'
import { fixtures } from '../protocol/fixtures'
import { GameContext } from '../net/context'
import { fakeStore } from '../net/testing'
import { GameLanding } from '../screens/GameLanding'
import { GameOver } from '../screens/GameOver'
import { LobbyView } from '../screens/Lobby'
import { UnknownGame } from '../screens/UnknownGame'
import { HomeScreen } from './Home'
import { JoinScreen } from './Join'
import { sampleGames } from './sampleGames'
import type {
  GameId,
  SkipboView,
  RoomPlayer,
  RoomSettings,
} from '../protocol/types'

/** Stage sizes from the design boards; the table lays out by container query. */
const viewports = {
  phone: { width: 360, height: 780 },
  tablet: { width: 768, height: 900 },
  desktop: { width: 1280, height: 800 },
} as const
type Viewport = keyof typeof viewports
type Theme = 'dark' | 'light'

const code = 'K7QWM'

/** The games whose theme the shared screens can be viewed in. */
const themedGames: Record<'skipbo' | 'rummikub', string> = {
  skipbo: 'Skip-Bo',
  rummikub: 'Rummikub',
}

/** The home and join pages read the store for their form; the gallery shows them with an inert one. */
const inert = fakeStore({ status: 'open' }).store
const withInertStore = (node: ReactNode) => (
  <GameContext.Provider value={inert}>{node}</GameContext.Provider>
)

function names(n: number): RoomPlayer[] {
  return Array.from({ length: n }, (_, seat) => ({
    seat,
    name: ['Ada', 'Bo', 'Cy', 'Dee'][seat],
    connected: true,
    away: false,
    ready: false,
  }))
}

function view(key: string): SkipboView {
  const msg = fixtures[key]
  if (msg.type !== 'game_state') throw new Error(`${key} is not game_state`)
  return msg.view as SkipboView
}

function room(key: string) {
  const msg = fixtures[key]
  if (msg.type !== 'room_state') throw new Error(`${key} is not room_state`)
  return msg.room
}

function Section({
  title,
  stage,
  children,
}: {
  title: string
  stage?: boolean
  children: ReactNode
}) {
  return (
    <section
      className={`gallery__section${stage ? ' gallery__section--stage' : ''}`}
    >
      <h2>{title}</h2>
      {children}
    </section>
  )
}

function Row({ children, ctx = 'lg' }: { children: ReactNode; ctx?: string }) {
  return <div className={`gallery__row sb-ctx-${ctx}`}>{children}</div>
}

/** Every component and table state, rendered from fixtures with no backend. */
export function Gallery() {
  const [viewport, setViewport] = useState<Viewport>('desktop')
  const [theme, setTheme] = useState<Theme>('dark')
  const [look, setLook] = useState<keyof typeof themedGames>('skipbo')
  // Fixed once per visit: the demo clocks count down from here instead of restarting on every render.
  const [mountedAt] = useState(() => Date.now())
  const size = viewports[viewport]
  const g2 = view('game2p')
  const opponent = g2.players[1]

  const table = (
    title: string,
    v: SkipboView,
    players: RoomPlayer[],
    rules?: RoomSettings,
  ) => (
    <Section title={title} stage>
      <AppRoot theme={theme} game={skipbo.id} {...size}>
        <GameTable view={v} players={players} code={code} rules={rules} />
      </AppRoot>
    </Section>
  )
  const lobby = room('lobby')
  const stage = (
    title: string,
    children: ReactNode,
    game: GameId | 'planet' = skipbo.id,
  ) => (
    <Section title={title} stage>
      <AppRoot theme={theme} game={game} {...size}>
        {children}
      </AppRoot>
    </Section>
  )

  const gameOver = (title: string, v: SkipboView, players: RoomPlayer[]) => (
    <Section title={title} stage>
      <AppRoot theme={theme} game={look} {...size}>
        <GameOver
          module={skipbo}
          view={v}
          players={players.map((p, i) => ({ ...p, ready: i === 0 }))}
          host={0}
          onRematch={() => {}}
          onStartNow={() => {}}
          onLeave={() => {}}
        />
      </AppRoot>
    </Section>
  )

  return (
    <div className="gallery" data-theme={theme}>
      <h1>Dev gallery</h1>
      <div
        role="toolbar"
        aria-label="Gallery controls"
        className="gallery__bar"
      >
        {(Object.keys(viewports) as Viewport[]).map((v) => (
          <button
            key={v}
            type="button"
            className="sb-btn"
            aria-pressed={viewport === v}
            onClick={() => setViewport(v)}
          >
            {v} ({viewports[v].width}×{viewports[v].height})
          </button>
        ))}
        <button
          type="button"
          className="sb-btn"
          onClick={() => setTheme(theme === 'dark' ? 'light' : 'dark')}
        >
          Theme: {theme} (light is unfinished and hidden in settings, #82)
        </button>
        <button
          type="button"
          className="sb-btn"
          onClick={() => setLook(look === 'skipbo' ? 'rummikub' : 'skipbo')}
        >
          Shared screens: {themedGames[look]}
        </button>
      </div>

      {stage('Rummikub: tiles and sets', <RummikubSpecimens />, 'rummikub')}
      {stage('Rummikub: racks', <RummikubRacks />, 'rummikub')}
      <RummikubTables
        stage={(title, table) => stage(title, table, 'rummikub')}
      />

      <Section title="Cards">
        <Row>
          {[1, 4, 8, 12, 0].map((v) => (
            <Card key={v} value={v} />
          ))}
          <Card value={null} />
          <Card value={undefined} emptyHint="1" />
          <Card value={7} selected />
          <Card value={7} disabled onClick={() => {}} />
        </Row>
      </Section>
      <Section title="Disco ball (landing)">
        <Row>
          <DiscoBall />
        </Row>
      </Section>
      <Section title="Piles">
        <Row ctx="xl">
          <BuildPile height={0} index={0} />
          <BuildPile height={7} index={1} legal />
          <BuildPile height={12} index={2} />
          <DrawPile count={82} />
        </Row>
        <Row ctx="md">
          <StockPile count={26} top={9} />
          <StockPile count={0} top={null} />
          <DiscardPile cards={[]} index={0} />
          <DiscardPile cards={[7, 4, 4]} index={1} />
        </Row>
      </Section>
      <Section title="Hand">
        <Hand cards={[12, 11, 0, 2, 5]} selected={2} onSelect={() => {}} />
      </Section>
      <Section title="Opponents">
        <Row ctx="md">
          <OpponentPanel
            player={names(2)[1]}
            view={opponent}
            seat={1}
            current
          />
          <OpponentPanel
            player={{ name: 'Cy', connected: false, away: true }}
            view={opponent}
            seat={2}
          />
        </Row>
      </Section>
      <Section title="Turn indicator and toasts">
        <Row>
          <TurnIndicator mine name="Ada" />
          <TurnIndicator mine={false} name="Bo" />
          <TurnIndicator mine={false} name="Cy" away />
        </Row>
        <div className="gallery__toasts">
          <Toast
            tone="event"
            title="Pile 1 cleared"
            text="It reached 12 and goes back to the draw pile."
          />
          <Toast tone="info" title="Bo reconnected" />
          <Toast
            tone="error"
            title="Illegal move"
            text="Card does not continue the build pile"
            onDismiss={() => {}}
          />
        </div>
      </Section>

      {[1, 2, 4].map((n) => (
        <Fragment key={n}>
          {stage(
            `Home: ${n} ${n === 1 ? 'game' : 'games'}`,
            withInertStore(
              <HomeScreen games={[skipbo, ...sampleGames].slice(0, n)} />,
            ),
            'planet',
          )}
        </Fragment>
      ))}
      {stage(
        'Join: invite link with the code filled in',
        withInertStore(<JoinScreen code={code} />),
        'planet',
      )}
      {stage(
        'Game landing: create a room or join one',
        withInertStore(<GameLanding module={skipbo} />),
        skipbo.id,
      )}
      {table('Table: 2 players', g2, names(2))}
      {table('Table: 3 players', view('game3p'), names(3))}
      {table('Table: 4 players', view('game4p'), names(4))}
      {table('Table: pile cleared', view('pileCleared'), names(2))}
      {table('Table: game over', view('gameOver'), names(2))}
      {gameOver(
        'Game over: 4 players, awards and stats',
        view('gameOver4p'),
        names(4),
      )}
      {stage(
        'Table: turn timer',
        <GameTable
          view={g2}
          players={names(2)}
          code={code}
          rules={{ stock: 'classic', timer: '30s' }}
          turnEndsAt={mountedAt + 24_000}
        />,
      )}
      {stage(
        'Table: turn timer, last ten seconds',
        <GameTable
          view={g2}
          players={names(2)}
          code={code}
          rules={{ stock: 'classic', timer: '30s' }}
          turnEndsAt={mountedAt + 8_000}
        />,
      )}
      {stage(
        'Table: you are away after two timeouts',
        <GameTable
          view={g2}
          players={names(2).map((p, i) => (i === 0 ? { ...p, away: true } : p))}
          code={code}
          rules={{ stock: 'classic', timer: '30s' }}
          onResume={() => {}}
        />,
      )}
      {table('Table: Quick rules badge', g2, names(2), {
        stock: 'quick',
        timer: 'off',
      })}
      {stage(
        'Shared parts: buttons, toasts, settings, errors, clock, reactions',
        withInertStore(
          <>
            <SettingsButton />
            <main className="sb-screen">
              <div className="sb-panel sb-lobby">
                <h1 className="sb-wordmark sb-landing__title">Shared</h1>
                <TurnIndicator mine name="Ada" />
                <TurnIndicator mine={false} name="Bo" />
                <div className="gallery__row">
                  <TurnClock endsAt={mountedAt + 600_000} mine />
                  <span className="sb-clock is-urgent">0:08</span>
                  <ReactionPicker onSend={() => {}} />
                  <ReactionBubble reaction="nice_one" />
                </div>
                <div className="gallery__row">
                  <span className="sb-status sb-status--online">Connected</span>
                  <span className="sb-status sb-status--turn">Turn</span>
                  <span className="sb-status sb-status--grace">
                    Disconnected
                  </span>
                  <span className="sb-status sb-status--away">Away</span>
                </div>
                <Toast
                  tone="event"
                  title="Bo played a run"
                  text="4 tiles went on the table."
                />
                <Toast tone="info" title="Bo reconnected" />
                <Toast
                  tone="error"
                  title="Illegal move"
                  text="That is not a set yet"
                  onDismiss={() => {}}
                />
                <input
                  className="sb-input is-invalid"
                  aria-label="Nickname with an error"
                  placeholder="e.g. Ada"
                />
                <p className="sb-help sb-help--error">
                  <Icon name="alert" />
                  That room does not exist.
                </p>
                <div className="sb-banner">
                  <span>You are away.</span>
                  <button type="button" className="sb-btn sb-btn--primary">
                    I’m back
                  </button>
                </div>
                <button type="button" className="sb-btn" disabled>
                  Disabled
                </button>
                <button
                  type="button"
                  className="sb-btn sb-btn--primary"
                  disabled
                >
                  Disabled primary
                </button>
              </div>
            </main>
          </>,
        ),
        look,
      )}
      {stage(
        'Lobby: host picks the rules',
        <LobbyView
          module={skipbo}
          room={{ ...lobby, you: lobby.host }}
          onStart={() => {}}
          onLeave={() => {}}
          onSettings={() => {}}
        />,
        look,
      )}
      {stage(
        'Lobby: guest sees the rules',
        <LobbyView
          module={skipbo}
          room={lobby}
          onStart={() => {}}
          onLeave={() => {}}
        />,
        look,
      )}
      {stage(
        'Game over: Quick rules',
        <GameOver
          module={skipbo}
          view={view('gameOver')}
          players={names(2)}
          host={0}
          rules={lobby.settings}
          onRematch={() => {}}
          onStartNow={() => {}}
          onLeave={() => {}}
        />,
        look,
      )}
      {stage('A game this page does not know', <UnknownGame />, 'planet')}
      {table(
        'Table: disconnected players',
        view('game3p'),
        room('disconnected').players,
      )}
    </div>
  )
}
