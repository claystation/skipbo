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
    // Everyone opts in with "Play again"; once the last one does, a new game
    // starts at once in the same room (no lobby step).
    const [first, ...rest] = players
    await first.page.getByRole('button', { name: 'Play again' }).click()
    await expect(
      first.page.getByRole('button', { name: 'Waiting for the others…' }),
    ).toBeDisabled()
    await expect(
      first.page.getByText(`1 of ${n} ready for another game`),
    ).toBeVisible()
    for (const p of rest)
      await p.page.getByRole('button', { name: 'Play again' }).click()
    for (const p of players) await expect(table(p)).toBeVisible()
    // The rematch is a real game, started by the next seat: it can be played out too.
    if (n === 2) await playToTheEnd(players)
  })
}

test('from the home page, one player creates a Skip-Bo room and another joins by code', async ({
  browser,
}) => {
  const ada = await openPlayer(browser, 'Ada')
  const bo = await openPlayer(browser, 'Bo')
  await ada.page.goto('/')
  await ada.page.getByRole('link', { name: /Clays SkipBo Paradijs/ }).click()
  await ada.page.getByLabel('Your nickname').fill(ada.name)
  await ada.page.getByRole('button', { name: 'Create room' }).click()
  await expect(ada.page.getByRole('region', { name: 'Lobby' })).toBeVisible()
  const code = (await ada.page.getByTestId('room-code').innerText()).trim()
  expect(code).toMatch(/^[A-Z0-9]{5}$/)

  await bo.page.goto('/')
  await bo.page.getByLabel('Your nickname').fill(bo.name)
  await bo.page.getByLabel(/Room code/).fill(code)
  await bo.page.getByRole('button', { name: 'Join room' }).click()
  await expect(bo.page.getByRole('region', { name: 'Lobby' })).toBeVisible()
  await expect(bo.page.getByTestId('room-code')).toHaveText(code)

  await startGame(ada)
  for (const p of [ada, bo]) await expect(table(p)).toBeVisible()
})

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

test('a reaction from one player shows up for the other', async ({
  browser,
}) => {
  const [ada, bo] = await seat(browser, 2)
  await ada.page.getByRole('button', { name: 'Send a reaction' }).click()
  await ada.page.getByRole('button', { name: 'Nice one!' }).click()
  // The sender's picker closes, and Bo gets the spoken announcement for Ada's reaction.
  await expect(ada.page.getByRole('group', { name: 'Reactions' })).toHaveCount(
    0,
  )
  await expect(bo.page.getByText('Ada: Nice one!')).toBeAttached()
})

test('the host picks the Quick rules and the guest sees them', async ({
  browser,
}) => {
  const [host, guest] = [
    await openPlayer(browser, 'Ada'),
    await openPlayer(browser, 'Bo'),
  ]
  await createRoomAndJoin([host, guest])
  // A controlled radio: it flips once the server confirms the new rules.
  await host.page.getByRole('radio', { name: /Quick/ }).click()
  await expect(host.page.getByRole('radio', { name: /Quick/ })).toBeChecked()
  await expect(
    guest.page.getByText('Rules: Quick · 15 stock cards'),
  ).toBeVisible()
  await expect(guest.page.getByRole('radio')).toHaveCount(0) // read-only for guests
  await startGame(host)
  for (const p of [host, guest]) {
    await expect(table(p)).toBeVisible()
    await expect(table(p).getByText('Quick', { exact: true })).toBeVisible()
  }
})

test('a player who runs out of time has the turn played for them', async ({
  browser,
}) => {
  const [host, guest] = [
    await openPlayer(browser, 'Ada'),
    await openPlayer(browser, 'Bo'),
  ]
  await createRoomAndJoin([host, guest])
  await host.page.getByRole('checkbox', { name: /Turn timer/ }).click()
  await expect(
    host.page.getByRole('checkbox', { name: /Turn timer/ }),
  ).toBeChecked()
  await startGame(host)
  for (const p of [host, guest]) {
    await expect(table(p)).toBeVisible()
    await expect(p.page.getByRole('timer')).toBeVisible()
  }
  // Nobody plays: the server runs the clock (2 s in the e2e server) and plays the turn.
  await expect(guest.page.getByText(/ran out of time/).first()).toBeVisible()
  await expect(host.page.getByText(/ran out of time/).first()).toBeVisible()
})
