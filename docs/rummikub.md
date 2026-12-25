# Rummikub rules as implemented

Based on the [official instructions](https://rummikub.com/wp-content/uploads/2019/12/2600-English.pdf). House choices are marked **(house)**.

## Tiles

106 tiles: numbers 1-13 in four colours, two of each, plus 2 jokers. A tile is an integer id, 0-105:

- `0..103`: `id = copy*52 + colour*13 + (value-1)`, with copy 0-1, colour 0 black, 1 blue, 2 orange, 3 red.
- `104`, `105`: jokers.

So `value = id%13 + 1` and `colour = (id%52)/13` for `id < 104`. Example: id 0 is a black 1, id 51 a red 13, id 52 the second black 1.

## Setup

2-4 players. Everyone gets 14 tiles (Quick: 10 **(house)**); the rest is the face-down pool. The first player of the first game is random, and rematches rotate the start **(house, same as Skip-Bo)**.

## Sets

- **Group**: 3 or 4 tiles with the same number, all different colours.
- **Run**: 3 to 13 tiles of one colour with consecutive numbers. 1 is low only; nothing follows 13.
- A joker stands for any tile. In a run its position decides its value.
- Points: a joker counts as the tile it stands for. If a set can be read both as a group and as a run, the reading with more points counts; on a tie it is a group.

On the wire a set is an ordered list. A run is listed low to high; a group in any order.

## A turn: do exactly one of these

1. **Play.** Submit the complete new table. It is accepted when
   - every tile that was on the table is still there,
   - at least one tile was added, all from your own rack,
   - every set is valid.
2. **Draw** one tile, which ends the turn. You may always draw instead of playing.
3. **Pass**, only when the pool is empty.

**Opening.** Your first play must be new sets made only of tiles from your rack, worth at least 30 points together. Existing sets must stay exactly as they are in that turn.

**Jokers on the table (house).** After opening, a joker moves like any other tile. It has to stay on the table and every set has to be valid. This is the most liberal of the published variants and needs no replacement tile.

**Out of time or away.** The server draws one tile, or passes if the pool is empty. Unsubmitted rearranging is lost. The official 3-tile penalty is not used **(house)**.

## End and score

- A player who empties their rack wins at once.
- When the pool is empty and every player passes in a row, the game is blocked. The lowest rack total wins; ties go to fewer tiles, then to the seat that comes first counting from the starting player.
- Rack total: tiles count their number, a joker counts 30.
- Emptied rack: each loser scores minus their rack total, the winner scores the sum of those totals.
- Blocked: each loser scores minus (their total - the winner's total), the winner scores the sum of those differences.
- One game is one round. Scores are not added up over rematches.

## Hidden information

Only your own rack and the table are visible. Other racks and the pool are counts. A tile id that is neither on the table nor in your rack is refused with **one** message, whether it is in the pool or in someone's rack, so a client cannot probe for tiles. After the game, `result` may carry counts and rack totals, never the tiles.
