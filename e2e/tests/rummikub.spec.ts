import { expect, test, type Page } from '@playwright/test'
import {
  createRoomAndJoin,
  mineTurn,
  openPlayer,
  playToTheEnd,
  rematch,
  seat,
  startGame,
  type Bot,
  type Player,
} from './helpers'
import { rackTile, rackTiles, rummikub, table } from './rummikub'

// The server deals 24 tiles and accepts any opening (see playwright.config.ts).
const RACK = 24
const game = 'rummikub'
const rack = (p: Player) => p.page.locator('[data-target="rack"] [data-tile]')

/** The player whose turn it is. */
async function onTheMove(players: Player[]): Promise<Player> {
  let found: Player | undefined
  await expect
    .poll(async () => {
      for (const p of players)
        if ((await mineTurn(p.page).count()) > 0) found = p
      return found !== undefined
    })
    .toBe(true)
  return found!
}

const sideways = (page: Page) =>
  page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)

for (const n of [2, 3, 4]) {
  test(`Rummikub: ${n} browsers play a seeded game to the end`, async ({
    browser,
  }) => {
    const players = await seat(browser, rummikub, n, { game })
    await playToTheEnd(rummikub, players)
    await rematch(rummikub, players)
    for (const p of players) await expect(rack(p)).toHaveCount(RACK)
  })
}

test('Rummikub: a reload mid-turn gets the seat and rack back', async ({
  browser,
}) => {
  const players = await seat(browser, rummikub, 2, { game })
  const p = await onTheMove(players)
  await expect(rack(p)).toHaveCount(RACK)
  const before = await rackTiles(p.page)
  // Mid-turn: a tile is on the table, but nothing has been sent.
  await rackTile(p.page, before[0]).click()
  await p.page.locator('[data-target="new"]').click()
  await expect(rack(p)).toHaveCount(RACK - 1)

  await p.page.reload()
  await expect(table(p)).toBeVisible()
  await expect(rack(p)).toHaveCount(RACK)
  expect(await rackTiles(p.page)).toEqual(before)
  await expect(p.page.locator('[data-set]')).toHaveCount(0)
  await expect(mineTurn(p.page)).toHaveCount(1)

  // The seat still works: this turn can be played, and the turn moves on and
  // comes back.
  const other = players.find((q) => q !== p)!
  await rummikub.player()(p)
  await expect(mineTurn(other.page)).toHaveCount(1)
  await rummikub.player()(other)
  await expect(mineTurn(p.page)).toHaveCount(1)
})

test('Rummikub: a phone-sized game finishes without sideways scrolling', async ({
  browser,
}) => {
  const phone = {
    viewport: { width: 390, height: 844 },
    isMobile: true,
    hasTouch: true,
  }
  const ada = await openPlayer(browser, 'Ada', phone)
  const bo = await openPlayer(browser, 'Bo')
  await createRoomAndJoin([ada, bo], { game })
  await startGame(ada)
  await expect(table(ada)).toBeVisible()
  expect(await sideways(ada.page)).toBeLessThanOrEqual(0)

  // Looked at again on every turn, as the sets pile up on the phone.
  const widths: number[] = []
  const watched: Bot = {
    ...rummikub,
    player: () => {
      const takeTurn = rummikub.player()
      return async (p) => {
        if (p === ada) widths.push(await sideways(p.page))
        await takeTurn(p)
      }
    },
  }
  await playToTheEnd(watched, [ada, bo])
  expect(widths.length).toBeGreaterThan(0)
  expect(Math.max(...widths)).toBeLessThanOrEqual(0)
  expect(await sideways(ada.page)).toBeLessThanOrEqual(0)
})

test('Rummikub: a tile can be dragged to the table and back', async ({
  browser,
}) => {
  const players = await seat(browser, rummikub, 2, { game })
  const p = await onTheMove(players)
  const { page } = p
  await expect(rack(p)).toHaveCount(RACK)
  const [id] = await rackTiles(page)
  const onTable = page.locator(`[data-set] [data-tile="${id}"]`)

  async function drag(from: string, to: string) {
    const start = (await page.locator(from).boundingBox())!
    const x = start.x + start.width / 2
    const y = start.y + start.height / 2
    await page.mouse.move(x, y)
    await page.mouse.down()
    // Far enough to be a drag; the "New set" target only shows during one.
    await page.mouse.move(x, y - 40, { steps: 4 })
    const end = (await page.locator(to).boundingBox())!
    await page.mouse.move(end.x + end.width / 2, end.y + end.height / 2, {
      steps: 8,
    })
    await page.mouse.up()
  }

  await drag(`[data-target="rack"] [data-tile="${id}"]`, '[data-target="new"]')
  await expect(onTable).toHaveCount(1)
  await expect(rackTile(page, id)).toHaveCount(0)

  await drag(`[data-set] [data-tile="${id}"]`, '[data-target="rack"]')
  await expect(rackTile(page, id)).toHaveCount(1)
  await expect(onTable).toHaveCount(0)
})

test('Rummikub: the host picks Quick and a timer and the guest sees both', async ({
  browser,
}) => {
  const host = await openPlayer(browser, 'Ada')
  const guest = await openPlayer(browser, 'Bo')
  await createRoomAndJoin([host, guest], { game })
  // Controlled radios: they flip once the server confirms the new rules.
  for (const name of [/Quick/, '1 minute']) {
    await host.page.getByRole('radio', { name }).click()
    await expect(host.page.getByRole('radio', { name })).toBeChecked()
  }
  await expect(
    guest.page.getByText('Rules: Quick · 10 tiles · 1 min turn timer'),
  ).toBeVisible()
  await expect(guest.page.getByRole('radio')).toHaveCount(0) // read-only for guests
  await startGame(host)
  for (const p of [host, guest]) {
    await expect(table(p)).toBeVisible()
    await expect(
      table(p).getByText('Quick · Timer', { exact: true }),
    ).toBeVisible()
    await expect(p.page.getByRole('timer')).toBeVisible()
  }
})

test('Rummikub: a player who runs out of time has a tile drawn for them', async ({
  browser,
}) => {
  const host = await openPlayer(browser, 'Ada')
  const guest = await openPlayer(browser, 'Bo')
  await createRoomAndJoin([host, guest], { game })
  await host.page.getByRole('radio', { name: '1 minute' }).click()
  await expect(host.page.getByRole('radio', { name: '1 minute' })).toBeChecked()
  await startGame(host)
  for (const p of [host, guest]) await expect(table(p)).toBeVisible()
  const slow = await onTheMove([host, guest])
  // Nobody plays: the server runs the clock (2 s in the e2e server) and draws.
  await expect(rack(slow)).toHaveCount(RACK + 1)
  for (const p of [host, guest])
    await expect(p.page.getByText(/ran out of time/).first()).toBeVisible()
})
