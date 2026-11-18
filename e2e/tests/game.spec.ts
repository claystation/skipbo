import { expect, test } from '@playwright/test'
import {
  createRoomAndJoin,
  openPlayer,
  playToTheEnd,
  startGame,
  table,
  type Player,
} from './helpers'

const names = ['Ada', 'Bo', 'Cy', 'Dee']

async function seat(browser: Parameters<typeof openPlayer>[0], n: number) {
  const players: Player[] = []
  for (const name of names.slice(0, n))
    players.push(await openPlayer(browser, name))
  await createRoomAndJoin(players)
  await startGame(players[0])
  for (const p of players) await expect(table(p)).toBeVisible()
  return players
}

for (const n of [2, 3, 4]) {
  test(`${n} browsers play a seeded game to the end`, async ({ browser }) => {
    const players = await seat(browser, n)
    await playToTheEnd(players)
    // Anyone can ask for a rematch, which takes the whole room back to its lobby.
    await players[0].page.getByRole('button', { name: 'Play again' }).click()
    await expect(
      players[0].page.getByRole('region', { name: 'Lobby' }),
    ).toBeVisible()
  })
}

test('a player who reloads mid-game gets their seat back', async ({
  browser,
}) => {
  const players = await seat(browser, 2)
  const [ada] = players
  const hand = ada.page
    .getByRole('group', { name: 'Your hand' })
    .locator('.sb-card')
  await expect(hand).toHaveCount(5)

  await ada.page.reload()
  await expect(table(ada)).toBeVisible()
  await expect(hand).toHaveCount(5)
  await expect(ada.page.getByText('Room', { exact: true })).toBeVisible()

  await playToTheEnd(players)
})

test('a phone-sized viewport fits the table and can finish a game', async ({
  browser,
}) => {
  const phone = {
    viewport: { width: 390, height: 844 },
    isMobile: true,
    hasTouch: true,
  }
  const ada = await openPlayer(browser, 'Ada', phone)
  const bo = await openPlayer(browser, 'Bo')
  await createRoomAndJoin([ada, bo])
  await startGame(ada)
  await expect(table(ada)).toBeVisible()

  const overflow = await ada.page.evaluate(
    () => document.documentElement.scrollWidth - window.innerWidth,
  )
  expect(overflow).toBeLessThanOrEqual(0)

  await playToTheEnd([ada, bo])
})
