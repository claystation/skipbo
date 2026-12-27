import { expect, type Page } from '@playwright/test'
import { endTurn, onTurn, type Bot, type Player } from './helpers'

export const table = (p: Player) =>
  p.page.getByRole('main', { name: 'Skip-Bo game table' })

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
async function takeTurn({ page }: Player) {
  while (await onTurn(page)) {
    if (await tryPlay(page)) continue
    await endTurn(page, async () => {
      if ((await mine(page, 'hand:0').count()) > 0) {
        await mine(page, 'hand:0').first().click()
        await page.locator('[data-target="discard:0"]').first().click()
      } else {
        await page.getByRole('button', { name: 'Pass turn' }).click()
      }
    })
    return
  }
}

export const skipbo: Bot = {
  table,
  player: () => takeTurn,
  describe: async (page) =>
    `hasHand=${(await mine(page, 'hand:0').count()) > 0}`,
}
