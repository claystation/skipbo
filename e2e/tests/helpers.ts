import {
  expect,
  type Browser,
  type BrowserContextOptions,
  type Locator,
  type Page,
} from '@playwright/test'

export interface Player {
  name: string
  page: Page
  /** A touch screen: bots tap instead of clicking. */
  touch: boolean
}

/** Opens a new isolated browser context (its own localStorage, like another person's browser). */
export async function openPlayer(
  browser: Browser,
  name: string,
  options: BrowserContextOptions = {},
): Promise<Player> {
  const context = await browser.newContext(options)
  return {
    name,
    page: await context.newPage(),
    touch: options.hasTouch ?? false,
  }
}

async function enter(p: Player, code?: string, game = 'skipbo') {
  await p.page.goto(code ? `/r/${code}` : `/${game}`)
  await p.page.getByLabel('Your nickname').fill(p.name)
  await p.page
    .getByRole('button', { name: code ? 'Join room' : 'Create room' })
    .click()
  await expect(p.page.getByRole('region', { name: 'Lobby' })).toBeVisible()
}

/**
 * The host creates a room on the game's page; the others join it through the invite link.
 * Returns the room code.
 */
export async function createRoomAndJoin(
  players: Player[],
  { game = 'skipbo' }: { game?: string } = {},
): Promise<string> {
  const [host, ...guests] = players
  await enter(host, undefined, game)
  const code = (await host.page.getByTestId('room-code').innerText()).trim()
  expect(code).toMatch(/^[A-Z0-9]{5}$/)
  for (const guest of guests) await enter(guest, code)
  return code
}

export async function startGame(host: Player) {
  await host.page.getByRole('button', { name: 'Start game' }).click()
}

const gameOver = (page: Page) => page.getByRole('region', { name: 'Game over' })
export const mineTurn = (page: Page) => page.locator('[data-my-turn="true"]')

/** Whether this player is on turn in a game that is still running. */
export async function onTurn(page: Page): Promise<boolean> {
  return (
    (await mineTurn(page).count()) > 0 && (await gameOver(page).count()) === 0
  )
}

/**
 * Does the action that ends my turn and waits for the turn to have ended. It
 * watches from inside the page, so a turn that comes straight back (the others
 * answer within milliseconds) is not mistaken for one that never ended.
 */
export async function endTurn(page: Page, action: () => Promise<void>) {
  await page.evaluate(() => {
    const w = window as unknown as { turnEnded: boolean }
    w.turnEnded = false
    const observer = new MutationObserver(() => {
      w.turnEnded = true
      observer.disconnect()
    })
    observer.observe(document.body, {
      subtree: true,
      attributeFilter: ['data-my-turn'],
    })
  })
  await action()
  await page.waitForFunction(
    () =>
      (window as unknown as { turnEnded: boolean }).turnEnded ||
      !document.querySelector('[data-my-turn="true"]'),
    undefined,
    { timeout: 10_000 },
  )
}

/** What a game's bot knows: how to take one turn, and how to say where it is. */
export interface Bot {
  /** The game's table, shown to every player once it has started. */
  table: (p: Player) => Locator
  /**
   * Makes the turn taker of one player for one game, so it may remember things
   * about that game. It is called only when it is that player's turn.
   */
  player: () => (p: Player) => Promise<void>
  /** The game's part of the message about a stuck bot. */
  describe: (page: Page) => Promise<string>
}

/** Opens `n` browsers, puts them in one room and starts the game. */
export async function seat(
  browser: Browser,
  bot: Bot,
  n: number,
  options: { game?: string } = {},
): Promise<Player[]> {
  const players: Player[] = []
  for (const name of ['Ada', 'Bo', 'Cy', 'Dee'].slice(0, n))
    players.push(await openPlayer(browser, name))
  await createRoomAndJoin(players, options)
  await startGame(players[0])
  for (const p of players) await expect(bot.table(p)).toBeVisible()
  return players
}

/**
 * Everyone opts in with "Play again"; once the last one does, a new game starts
 * at once in the same room (no lobby step).
 */
export async function rematch(bot: Bot, players: Player[]) {
  const [first, ...rest] = players
  await first.page.getByRole('button', { name: 'Play again' }).click()
  await expect(
    first.page.getByRole('button', { name: 'Waiting for the others…' }),
  ).toBeDisabled()
  await expect(
    first.page.getByText(`1 of ${players.length} ready for another game`),
  ).toBeVisible()
  for (const p of rest)
    await p.page.getByRole('button', { name: 'Play again' }).click()
  for (const p of players) await expect(bot.table(p)).toBeVisible()
}

/** A bot gives up after this long without the game moving on, so a stuck game fails with a useful message. */
const STALL_TIMEOUT_MS = 60_000

/** Shared by the bots of one game: when one fails, the others stop instead of playing on. */
interface Run {
  stopped: boolean
}

async function describeState(bot: Bot, p: Player): Promise<string> {
  const { page } = p
  const [turn, over, game] = await Promise.all([
    mineTurn(page).count(),
    gameOver(page).count(),
    bot.describe(page),
  ]).catch(() => [-1, -1, 'unknown'] as const)
  return `myTurn=${turn > 0} gameOver=${over > 0} ${game} url=${page.url()}`
}

/** Plays this player's turns until the game ends. */
export async function playUntilOver(
  bot: Bot,
  p: Player,
  run: Run = { stopped: false },
) {
  const { page } = p
  const takeTurn = bot.player()
  let deadline = Date.now() + STALL_TIMEOUT_MS // pushed back whenever this bot makes progress
  try {
    while ((await gameOver(page).count()) === 0) {
      if (run.stopped) return
      if (Date.now() > deadline) throw new Error('no progress')
      if ((await mineTurn(page).count()) > 0) {
        await takeTurn(p)
        deadline = Date.now() + STALL_TIMEOUT_MS
      } else {
        // Sleep until it is my turn or the game ends. Short slices so a failed
        // bot elsewhere (run.stopped) and the deadline are noticed. Watched in
        // the page: a locator's wait looks only every half second after a while.
        await page
          .waitForFunction(
            () =>
              document.querySelector(
                '[data-my-turn="true"], [aria-label="Game over"]',
              ),
            undefined,
            { timeout: 1_000 },
          )
          .then(() => (deadline = Date.now() + STALL_TIMEOUT_MS))
          .catch((e: Error) => {
            if (e.name !== 'TimeoutError') throw e
          })
      }
    }
  } catch (err) {
    run.stopped = true
    if (page.isClosed()) return // the test is already over
    const cause = err instanceof Error ? err.message : String(err)
    throw new Error(
      `${p.name}'s bot is stuck (${cause}); ${await describeState(bot, p)}`,
      { cause: err },
    )
  }
}

/**
 * Every player plays at once until the game-over screen shows. Returns the
 * winner's name, after checking that everyone agrees on who it is.
 */
export async function playToTheEnd(
  bot: Bot,
  players: Player[],
): Promise<string> {
  const run: Run = { stopped: false }
  await Promise.all(players.map((p) => playUntilOver(bot, p, run)))
  const headings = await Promise.all(
    players.map((p) =>
      gameOver(p.page).getByRole('heading', { level: 1 }).innerText(),
    ),
  )
  const winners = players.filter((_, i) => headings[i] === 'You win!')
  expect(winners).toHaveLength(1)
  players.forEach((p, i) => {
    if (p !== winners[0]) expect(headings[i]).toBe(`${winners[0].name} wins!`)
  })
  return winners[0].name
}
