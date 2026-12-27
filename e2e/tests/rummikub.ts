import { type Locator, type Page } from '@playwright/test'
import { endTurn, onTurn, type Bot, type Player } from './helpers'

export const table = (p: Player) =>
  p.page.getByRole('main', { name: 'Rummikub game table' })

/** The ids of the tiles on my rack, sorted, however the rack is ordered. */
export const rackTiles = (page: Page) =>
  page.evaluate(() =>
    [...document.querySelectorAll('[data-target="rack"] [data-tile]')]
      .map((e) => Number(e.getAttribute('data-tile')))
      .sort((a, b) => a - b),
  )

export const rackTile = (page: Page, id: number) =>
  page.locator(`[data-target="rack"] [data-tile="${id}"]`)

type Move = { newSet: number[] } | { tile: number; set: number } | null

/**
 * A new group or run from the rack, or else (once this player has opened) one
 * tile that extends a set on the table. One round trip per decision.
 */
const findMove = (page: Page, opened: boolean) =>
  page.evaluate((opened): Move => {
    // A tile id below 104 gives its value and colour (docs/rummikub.md).
    const read = (el: Element) => {
      const id = Number(el.getAttribute('data-tile'))
      return { id, value: (id % 13) + 1, colour: Math.floor((id % 52) / 13) }
    }
    const tiles = (root: string) =>
      [...document.querySelectorAll(`${root} [data-tile]`)].map(read)
    const held = tiles('[data-target="rack"]')
    const rack = held.filter((t) => t.id < 104)
    const jokers = held.filter((t) => t.id >= 104).map((t) => t.id)
    // Two tiles of a set and a joker make one too.
    for (const size of jokers.length > 0 ? [3, 2] : [3]) {
      const made = (ids: number[]) => ({
        newSet: size === 3 ? ids : [...ids, jokers[0]],
      })
      for (let value = 1; value <= 13; value++) {
        const group = new Map(
          rack.filter((t) => t.value === value).map((t) => [t.colour, t.id]),
        )
        if (group.size >= size) return made([...group.values()])
      }
      for (let colour = 0; colour < 4; colour++) {
        let run: number[] = []
        for (let value = 1; value <= 14; value++) {
          const next = rack.find(
            (t) => t.colour === colour && t.value === value,
          )
          if (next) run.push(next.id)
          else if (run.length >= size) return made(run)
          else run = []
        }
      }
    }
    if (!opened) return null
    for (const el of document.querySelectorAll('[data-set]')) {
      const set = Number(el.getAttribute('data-set'))
      const old = tiles(`[data-set="${set}"]`)
      // What a joker stands for is not worked out; leave those sets alone.
      if (old.some((t) => t.id >= 104)) continue
      const isGroup = old.every((t) => t.value === old[0].value)
      if (jokers.length > 0 && old.length < (isGroup ? 4 : 13))
        return { tile: jokers[0], set }
      const low = Math.min(...old.map((t) => t.value))
      const high = Math.max(...old.map((t) => t.value))
      const fits = rack.find((t) =>
        isGroup
          ? old.length < 4 &&
            t.value === old[0].value &&
            old.every((o) => o.colour !== t.colour)
          : t.colour === old[0].colour &&
            // At either end, or far enough inside to split the run in two.
            (t.value === low - 1 ||
              t.value === high + 1 ||
              (t.value >= low + 2 && t.value <= high - 2)),
      )
      if (fits) return { tile: fits.id, set }
    }
    return null
  }, opened)

/** A tap on a touch screen, a click otherwise. */
const press = (p: Player, target: Locator) =>
  p.touch ? target.tap() : target.click()

export const rummikub: Bot = {
  table,
  player: () => {
    // The page does not say whether I have opened, so remember my own first set.
    let opened = false
    return async (p) => {
      const { page } = p
      if (!(await onTurn(page))) return
      // Lay down everything that fits, then play it all as one turn: games
      // end in far fewer turns than with one set or tile at a time.
      let laid = false
      for (
        let move = await findMove(page, opened);
        move;
        move = await findMove(page, opened)
      ) {
        if ('newSet' in move) {
          for (const id of move.newSet) await press(p, rackTile(page, id))
          await press(p, page.locator('[data-target="new"]'))
        } else {
          await press(p, rackTile(page, move.tile))
          await press(
            p,
            page.getByRole('button', {
              name: `Add to set ${move.set + 1}`,
              exact: true,
            }),
          )
        }
        laid = true
      }
      const finish = laid ? /^Play \d/ : /^(Draw tile|Pass turn)$/
      await endTurn(page, () =>
        press(p, page.getByRole('button', { name: finish })),
      )
      if (laid) opened = true
    }
  },
  describe: async (page) =>
    `rack=[${await rackTiles(page)}] sets=${await page.locator('[data-set]').count()}`,
}
