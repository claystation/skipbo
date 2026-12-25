// Package awards gives every seat a different award once a game is over. Each
// game scores how strongly a seat deserves each of its awards; Assign picks the
// combination with the highest total. It is pure, like the game engines.
package awards

// Claim says how strongly a seat deserves an award: 0 means not at all, 1 is
// the clear best. Value is the number shown in the reason text.
type Claim struct {
	Strength float64
	Value    int
}

// FallbackStrength is a participation claim, below any real claim, so every
// seat can always be given a distinct award however close the game was.
const FallbackStrength = 0.001

// minAssignmentMargin: totals closer than this count as ties.
const minAssignmentMargin = 1e-9

// extent returns the lowest and highest value of get over the players.
func extent[F any](all []F, get func(F) int) (lo, hi int) {
	lo, hi = get(all[0]), get(all[0])
	for _, o := range all[1:] {
		lo, hi = min(lo, get(o)), max(hi, get(o))
	}
	return lo, hi
}

// Most claims the award for whoever has the highest value (all of them, on a
// tie), provided it reaches atLeast so that "most wilds" is never given for a
// single wild.
func Most[F any](atLeast int, get func(F) int) func([]F, F) Claim {
	return func(all []F, f F) Claim {
		_, top := extent(all, get)
		v := get(f)
		if v < atLeast || v < top { // only the best (or a tie for best) can wear the title
			return Claim{Value: v}
		}
		return Claim{Strength: 1, Value: v}
	}
}

// Fewest claims the award for whoever has the lowest value, but only when the
// players actually differ: a four-way tie on zero is not an achievement.
func Fewest[F any](get func(F) int) func([]F, F) Claim {
	return func(all []F, f F) Claim {
		lo, hi := extent(all, get)
		v := get(f)
		if hi == lo || v > lo {
			return Claim{Value: v}
		}
		return Claim{Strength: 1, Value: v}
	}
}

// Assign chooses one distinct award per seat with the highest total strength.
// claims[seat][award] holds every seat's claim to every award; all seats must
// have the same number of awards. Of equally good assignments it returns the
// first found, trying seats in the given order and awards in index order (so
// callers list awards in tie-break order). The search is factorial, which is
// instant for a few seats and awards (it only looks at awards a seat has a
// claim to).
func Assign(claims [][]Claim, order []int) []int {
	n := len(claims)
	nAwards := 0
	if n > 0 {
		nAwards = len(claims[0])
	}
	// Only awards a seat has some claim to can be part of the best assignment:
	// the fallbacks always have one and there are at least as many as seats.
	options := make([][]int, n)
	for seat, cs := range claims {
		for j, c := range cs {
			if c.Strength > 0 {
				options[seat] = append(options[seat], j)
			}
		}
	}
	best, cur := make([]int, n), make([]int, n)
	bestTotal := -1.0
	used := make([]bool, nAwards)
	var walk func(k int, total float64)
	walk = func(k int, total float64) {
		if k == n {
			if total > bestTotal+minAssignmentMargin {
				bestTotal = total
				copy(best, cur)
			}
			return
		}
		seat := order[k]
		for _, j := range options[seat] {
			if used[j] {
				continue
			}
			used[j], cur[seat] = true, j
			walk(k+1, total+claims[seat][j].Strength)
			used[j] = false
		}
	}
	walk(0, 0)
	return best
}
