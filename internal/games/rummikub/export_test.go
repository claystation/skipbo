package rummikub

// CloneGame exposes cloneGame to the external tests, which check that a refused
// move changes nothing, private counters included.
func CloneGame(g *Game) *Game { return cloneGame(g) }
