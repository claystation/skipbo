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

async function enter(p: Player, code?: string) {
  await p.page.goto(code ? `/r/${code}` : '/')
  await p.page.getByLabel('Your nickname').fill(p.name)
  await p.page
    .getByRole('button', { name: code ? 'Join room' : 'Create room' })
    .click()
  await expect(p.page.getByRole('region', { name: 'Lobby' })).toBeVisible()
}

/** The host creates a room; the others join it through the invite link. Returns the room code. */
export async function createRoomAndJoin(players: Player[]): Promise<string> {
  const [host, ...guests] = players
  await enter(host)
  const code = (
    await host.page.locator('[aria-label="Lobby"] b').first().innerText()
  ).trim()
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
        '[data-target^="build:"], .sb-mine [data-source]',
      ),
    ]
      .map((e) => e.getAttribute('aria-label'))
      .join('|'),
  )

const mineTurn = (page: Page) => page.locator('.sb-mine.is-turn')
const mine = (page: Page, source: string) =>
  page.locator(`.sb-mine [data-source="${source}"]`)

/**
 * Looks for a card (stock first, then discard tops, then the hand) that fits a
 * build pile, reading only the accessible labels. One round trip per decision.
 */
const findPlay = (page: Page) =>
  page.evaluate(() => {
    const value = (label: string | null) => {
      const m = label?.match(/Skip-Bo|(?:Card|top card) (\d+)/)
      return m ? (m[0] === 'Skip-Bo' ? 0 : Number(m[1])) : null
    }
    const builds = [
      ...document.querySelectorAll('[data-target^="build:"]'),
    ].map((e) => {
      const m = e.getAttribute('aria-label')?.match(/top card (\d+)/)
      return m ? Number(m[1]) : 0
    })
    const order = ['stock', 'discard:0', 'discard:1', 'discard:2', 'discard:3']
    for (let i = 0; i < 5; i++) order.push(`hand:${i}`)
    for (const source of order) {
      const el = document.querySelector(`.sb-mine [data-source="${source}"]`)
      const v = el ? value(el.getAttribute('aria-label')) : null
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
  await page.locator(`[data-target="build:${play.build}"].is-legal`).click()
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

/** Plays this player's turns until the game ends. */
export async function playUntilOver(p: Player) {
  const { page } = p
  while ((await gameOver(page).count()) === 0) {
    if ((await mineTurn(page).count()) > 0) await takeTurn(page)
    else {
      // Sleep until it is my turn or the game ends instead of polling.
      await page
        .locator('.sb-mine.is-turn, [aria-label="Game over"]')
        .first()
        .waitFor()
    }
  }
}

/**
 * Every player plays at once until the game-over screen shows. Returns the
 * winner's name, after checking that everyone agrees on who it is.
 */
export async function playToTheEnd(players: Player[]): Promise<string> {
  await Promise.all(players.map(playUntilOver))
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
