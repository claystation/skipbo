// Package rummikubtest is a test helper: a bot that plays legal Rummikub moves
// through the engine's exported API. Tests import it to play whole games; no
// production code does.
package rummikubtest

import (
	"math/rand"
	"slices"

	"github.com/claystation/skipbo/internal/games/rummikub"
)

// minSet is the fewest tiles in a group or run (the engine's rule).
const minSet = 3

// Table returns the complete new table the current seat should play, or nil
// when the bot has no play and should draw or pass. It never changes g. The
// same state and rng always give the same answer.
func Table(g *rummikub.Game, rng *rand.Rand) [][]rummikub.Tile {
	seat := g.Current
	rack := slices.Clone(g.Racks[seat])
	rng.Shuffle(len(rack), func(i, j int) { rack[i], rack[j] = rack[j], rack[i] })

	fresh, rest := findSets(rack)
	if !g.Opened[seat] {
		points := 0
		for _, set := range fresh {
			_, p := rummikub.Evaluate(set)
			points += p
		}
		if len(fresh) == 0 || points < g.Config.InitialMeld {
			return nil
		}
		return append(copyTable(g.Table), fresh...)
	}

	trial := append(copyTable(g.Table), fresh...)
	if rng.Intn(4) == 0 {
		trial = splitLongRun(trial, rng)
	}
	placed := attach(trial, rest)
	if placed == 0 && len(fresh) == 0 {
		return nil
	}
	return trial
}

// Turn lets the current seat act: the bot's table if it has one, else a draw,
// else a pass. It returns the engine's error for the move it made.
func Turn(g *rummikub.Game, rng *rand.Rand) error {
	seat := g.Current
	table := Table(g, rng)
	switch {
	case table != nil:
		return g.Play(seat, table)
	case len(g.Pool) > 0:
		return g.Draw(seat)
	default:
		return g.Pass(seat)
	}
}

// findSets greedily takes valid sets from rack: maximal runs of three or more
// consecutive numbers per colour, then groups of one value, then sets that
// use one joker. It returns the sets and the tiles that were not used.
func findSets(rack []rummikub.Tile) ([][]rummikub.Tile, []rummikub.Tile) {
	free := slices.Clone(rack)
	var sets [][]rummikub.Tile
	take := func(set []rummikub.Tile) {
		sets = append(sets, set)
		free = slices.DeleteFunc(free, func(t rummikub.Tile) bool { return slices.Contains(set, t) })
	}

	for colour := range rummikub.Colours {
		for v := 1; v <= rummikub.MaxValue; v++ {
			var run []rummikub.Tile
			for w := v; w <= rummikub.MaxValue; w++ {
				t, ok := numberedTile(free, colour, w)
				if !ok {
					break
				}
				run = append(run, t)
			}
			if len(run) >= minSet {
				take(run)
				v += len(run) - 1
			}
		}
	}

	for v := 1; v <= rummikub.MaxValue; v++ {
		var group []rummikub.Tile
		var used [rummikub.Colours]bool
		for _, t := range free {
			if rummikub.Value(t) == v && !used[rummikub.Colour(t)] {
				used[rummikub.Colour(t)] = true
				group = append(group, t)
			}
		}
		if len(group) >= minSet {
			take(group)
		}
	}

	for _, j := range slices.Clone(free) {
		if !rummikub.IsJoker(j) || !slices.Contains(free, j) {
			continue
		}
		if set := jokerSet(free, j); set != nil {
			take(set)
		}
	}
	return sets, free
}

// numberedTile returns a tile of the given colour and value from tiles.
func numberedTile(tiles []rummikub.Tile, colour, value int) (rummikub.Tile, bool) {
	for _, t := range tiles {
		if !rummikub.IsJoker(t) && rummikub.Colour(t) == colour && rummikub.Value(t) == value {
			return t, true
		}
	}
	return 0, false
}

// jokerSet returns a valid set made of j and two numbered tiles from free, or nil.
func jokerSet(free []rummikub.Tile, j rummikub.Tile) []rummikub.Tile {
	for i, a := range free {
		for _, b := range free[i+1:] {
			if rummikub.IsJoker(a) || rummikub.IsJoker(b) || !near(a, b) {
				continue
			}
			lo, hi := a, b
			if rummikub.Value(hi) < rummikub.Value(lo) {
				lo, hi = hi, lo
			}
			for _, cand := range [][]rummikub.Tile{{lo, hi, j}, {lo, j, hi}, {j, lo, hi}} {
				if kind, _ := rummikub.Evaluate(cand); kind != rummikub.Invalid {
					return cand
				}
			}
		}
	}
	return nil
}

// near reports whether two numbered tiles could share a set with one joker: the
// same value, or the same colour with values at most two apart.
func near(a, b rummikub.Tile) bool {
	if rummikub.Value(a) == rummikub.Value(b) {
		return true
	}
	gap := rummikub.Value(a) - rummikub.Value(b)
	return rummikub.Colour(a) == rummikub.Colour(b) && gap >= -2 && gap <= 2
}

// attach puts each tile of rest on the table where a set accepts it, and
// returns how many it placed. It edits table in place; the sets must be copies.
func attach(table [][]rummikub.Tile, rest []rummikub.Tile) int {
	placed := 0
	for _, t := range rest {
		for i, set := range table {
			if ext, ok := extend(set, t); ok {
				table[i] = ext
				placed++
				break
			}
		}
	}
	return placed
}

// extend returns set with t added at either end, if the result is a valid set.
func extend(set []rummikub.Tile, t rummikub.Tile) ([]rummikub.Tile, bool) {
	for _, cand := range [][]rummikub.Tile{append(slices.Clone(set), t), append([]rummikub.Tile{t}, set...)} {
		if kind, _ := rummikub.Evaluate(cand); kind != rummikub.Invalid {
			return cand, true
		}
	}
	return nil, false
}

// splitLongRun splits one run of six or more tiles into two runs of at least
// three tiles each, if it can. The table is returned unchanged otherwise.
func splitLongRun(table [][]rummikub.Tile, rng *rand.Rand) [][]rummikub.Tile {
	var long []int
	for i, set := range table {
		if len(set) >= 6 {
			if kind, _ := rummikub.Evaluate(set); kind == rummikub.Run {
				long = append(long, i)
			}
		}
	}
	if len(long) == 0 {
		return table
	}
	i := long[rng.Intn(len(long))]
	set := table[i]
	k := 3 + rng.Intn(len(set)-5) // both pieces keep at least three tiles
	left, right := slices.Clone(set[:k]), slices.Clone(set[k:])
	for _, piece := range [][]rummikub.Tile{left, right} {
		if kind, _ := rummikub.Evaluate(piece); kind == rummikub.Invalid {
			return table
		}
	}
	out := make([][]rummikub.Tile, 0, len(table)+1)
	out = append(out, table[:i]...)
	out = append(out, left, right)
	return append(out, table[i+1:]...)
}

// copyTable returns a deep copy of table.
func copyTable(table [][]rummikub.Tile) [][]rummikub.Tile {
	out := make([][]rummikub.Tile, len(table))
	for i, set := range table {
		out[i] = slices.Clone(set)
	}
	return out
}
