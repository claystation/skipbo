import {
  expect,
  type Browser,
  type BrowserContextOptions,
  type Page,
} from '@playwright/test'

export interface Player {
  name: string
  page: Page
}

/** Opens a new isolated browser context (its own localStorage, like another person's browser). */
export async function openPlayer(
  browser: Browser,
  name: string,
  options: BrowserContextOptions = {},
): Promise<Player> {
  const context = await browser.newContext(options)
  return { name, page: await context.newPage() }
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

export const table = (p: Player) =>
  p.page.getByRole('main', { name: 'Skip-Bo game table' })
const gameOver = (page: Page) => page.getByRole('region', { name: 'Game over' })

/** What a play changes on screen: the build piles, my stock and my hand. */
const boardKey = (page: Page) =>
  page.evaluate(() =>
    [
      ...document.querySelectorAll(
        '[data-target^="build:"], [data-testid="my-cards"] [data-source]',
      ),
    ]
      .map(
        (e) =>
          `${e.getAttribute('data-source') ?? e.getAttribute('data-target')}=${e.getAttribute('data-value')}`,
      )
      .join('|'),
  )

const mineTurn = (page: Page) => page.locator('[data-my-turn="true"]')
const mine = (page: Page, source: string) =>
  page.locator(`[data-testid="my-cards"] [data-source="${source}"]`)

/**
 * Looks for a card (stock first, then discard tops, then the hand) that fits a
 * build pile, reading only the accessible labels. One round trip per decision.
 */
const findPlay = (page: Page) =>
  page.evaluate(() => {
    // data-value is the card number (0 = Skip-Bo); absent on empty or face-down cards.
    const value = (el: Element | null) => {
      const v = el?.getAttribute('data-value')
      return v == null ? null : Number(v)
    }
    const builds = [
      ...document.querySelectorAll('[data-target^="build:"]'),
    ].map((e) => value(e) ?? 0)
    const order = ['stock', 'discard:0', 'discard:1', 'discard:2', 'discard:3']
    for (let i = 0; i < 5; i++) order.push(`hand:${i}`)
    for (const source of order) {
      const el = document.querySelector(
        `[data-testid="my-cards"] [data-source="${source}"]`,
      )
      const v = value(el)
      if (v === null) continue
      const build = builds.findIndex((h) => v === 0 || v === h + 1)
      if (build >= 0) return { source, build }
    }
    return null
  })

/** Plays one card if any fits a build pile. Returns whether it did. */
async function tryPlay(page: Page): Promise<boolean> {
  const play = await findPlay(page)
  if (!play) return false
  const before = await boardKey(page)
  await mine(page, play.source).first().click()
  await page
    .locator(`[data-target="build:${play.build}"][data-legal="true"]`)
    .click()
  await expect
    .poll(() => boardKey(page), { intervals: [25, 50, 100] })
    .not.toBe(before)
  return true
}

/** One whole turn, played greedily: build while possible, then discard (or pass with no hand). */
async function takeTurn(page: Page) {
  while (
    (await mineTurn(page).count()) > 0 &&
    (await gameOver(page).count()) === 0
  ) {
    if (await tryPlay(page)) continue
    if ((await mine(page, 'hand:0').count()) > 0) {
      await mine(page, 'hand:0').first().click()
      await page.locator('[data-target="discard:0"]').first().click()
    } else {
      await page.getByRole('button', { name: 'Pass turn' }).click()
    }
    await expect(mineTurn(page)).toHaveCount(0)
    return
  }
}

/** A bot gives up after this long without the game moving on, so a stuck game fails with a useful message. */
const STALL_TIMEOUT_MS = 60_000

/** Shared by the bots of one game: when one fails, the others stop instead of playing on. */
interface Run {
  stopped: boolean
}

async function describeState(p: Player): Promise<string> {
  const { page } = p
  const [turn, over, hand] = await Promise.all([
    mineTurn(page).count(),
    gameOver(page).count(),
    mine(page, 'hand:0').count(),
  ]).catch(() => [-1, -1, -1])
  return `myTurn=${turn > 0} gameOver=${over > 0} hasHand=${hand > 0} url=${page.url()}`
}

/** Plays this player's turns until the game ends. */
export async function playUntilOver(p: Player, run: Run = { stopped: false }) {
  const { page } = p
  let deadline = Date.now() + STALL_TIMEOUT_MS // pushed back whenever this bot makes progress
  try {
    while ((await gameOver(page).count()) === 0) {
      if (run.stopped) return
      if (Date.now() > deadline) throw new Error('no progress')
      if ((await mineTurn(page).count()) > 0) {
        await takeTurn(page)
        deadline = Date.now() + STALL_TIMEOUT_MS
      } else {
        // Sleep until it is my turn or the game ends. Short slices so a failed
        // bot elsewhere (run.stopped) and the deadline are noticed.
        await mineTurn(page)
          .or(gameOver(page))
          .first()
          .waitFor({ timeout: 1_000 })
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
      `${p.name}'s bot is stuck (${cause}); ${await describeState(p)}`,
      { cause: err },
    )
  }
}

/**
 * Every player plays at once until the game-over screen shows. Returns the
 * winner's name, after checking that everyone agrees on who it is.
 */
export async function playToTheEnd(players: Player[]): Promise<string> {
  const run: Run = { stopped: false }
  await Promise.all(players.map((p) => playUntilOver(p, run)))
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
