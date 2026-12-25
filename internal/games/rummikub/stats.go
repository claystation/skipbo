package rummikub

import "slices"

// Reasons a game ends, as sent in Result.Reason.
const (
	ReasonEmptyRack = "empty_rack"
	ReasonBlocked   = "blocked"
)

// PlayerStats are the per-player numbers shown on the game-over screen. Score
// and TilesLeft are worked out when the game ends; the rest are counted by the
// engine as moves are applied.
type PlayerStats struct {
	Score        int `json:"score"`        // see "End and score" in docs/rummikub.md
	TilesPlayed  int `json:"tilesPlayed"`  // from the rack to the table
	SetsLaid     int `json:"setsLaid"`     // sets made only of own rack tiles
	TilesMoved   int `json:"tilesMoved"`   // table tiles rearranged
	JokersPlayed int `json:"jokersPlayed"` // jokers played from the rack
	TilesDrawn   int `json:"tilesDrawn"`
	MostInTurn   int `json:"mostInTurn"` // most tiles played in one turn
	TilesLeft    int `json:"tilesLeft"`  // on the rack at the end
}

// Result is the end-of-game recap. It carries counts and rack totals only,
// never the tiles that are still in a rack.
type Result struct {
	Reason string        `json:"reason"` // ReasonEmptyRack or ReasonBlocked
	Stats  []PlayerStats `json:"stats"`  // by seat
	Awards []Award       `json:"awards"` // by seat; no two seats share an ID (see awards.go)
}

// Award is one title given at the end of a game.
type Award struct {
	ID    string `json:"id"`
	Value int    `json:"value"`
}

// tally is everything counted while the game runs. The embedded PlayerStats
// are shown to clients; the rest only feed the awards.
type tally struct {
	PlayerStats
	openingPoints int // points of the opening play
	openingTurn   int // own turn number of the opening play; 0 if the seat has not opened
	ownTurns      int // accepted plays, draws and passes by this seat
	streak        int // consecutive own turns with a play, ending with the latest
	longestStreak int
	longestRun    int // longest run on the table right after an own play that contains one of its tiles
}

// tallyFor returns the counters of a seat, creating them on first use so a
// Game assembled by hand (as tests do) still counts.
func (g *Game) tallyFor(seat int) *tally {
	if len(g.tallies) < len(g.Racks) {
		g.tallies = append(g.tallies, make([]tally, len(g.Racks)-len(g.tallies))...)
	}
	return &g.tallies[seat]
}

// tallyAt reads a seat's counters without touching the game, so building a
// view never writes to it. A seat that never moved has all-zero counters.
func (g *Game) tallyAt(seat int) tally {
	if seat < len(g.tallies) {
		return g.tallies[seat]
	}
	return tally{}
}

// countPlay counts an accepted play of seat that turns the table into sets. It
// must run before the table and the rack are replaced, as it reads both.
func (g *Game) countPlay(seat int, sets [][]Tile) {
	var inRack [TileCount]bool
	for _, t := range g.Racks[seat] {
		inRack[t] = true
	}
	opening := !g.Opened[seat]

	t := g.tallyFor(seat)
	t.ownTurns++
	t.streak++
	t.longestStreak = max(t.longestStreak, t.streak)

	played, jokers, laidPoints := 0, 0, 0
	for _, set := range sets {
		fromRack := 0
		for _, tl := range set {
			if inRack[tl] {
				fromRack++
				if IsJoker(tl) {
					jokers++
				}
			}
		}
		played += fromRack
		if fromRack == len(set) && len(set) > 0 {
			t.SetsLaid++
			_, points := Evaluate(set)
			laidPoints += points
		}
		if fromRack > 0 {
			if kind, _ := Evaluate(set); kind == Run {
				t.longestRun = max(t.longestRun, len(set))
			}
		}
	}

	t.TilesPlayed += played
	t.JokersPlayed += jokers
	t.MostInTurn = max(t.MostInTurn, played)
	t.TilesMoved += movedTiles(g.Table, sets)
	if opening {
		t.openingPoints = laidPoints
		t.openingTurn = t.ownTurns
	}
}

// countDraw counts an accepted draw of seat, which ends a play streak.
func (g *Game) countDraw(seat int) {
	t := g.tallyFor(seat)
	t.TilesDrawn++
	t.ownTurns++
	t.streak = 0
}

// countPass counts an accepted pass of seat, which ends a play streak.
func (g *Game) countPass(seat int) {
	t := g.tallyFor(seat)
	t.ownTurns++
	t.streak = 0
}

// movedTiles counts the table tiles rearranged by a play. For each old set it
// takes the tiles that are not in its largest new set together.
func movedTiles(old, sets [][]Tile) int {
	moved := 0
	for _, o := range old {
		best := 0
		for _, set := range sets {
			together := 0
			for _, tl := range o {
				if slices.Contains(set, tl) {
					together++
				}
			}
			best = max(best, together)
		}
		moved += len(o) - best
	}
	return moved
}

// result builds the end-of-game recap. It needs a winner.
func (g *Game) result() *Result {
	reason := ReasonBlocked
	if len(g.Racks[g.Winner]) == 0 {
		reason = ReasonEmptyRack
	}
	winnerTotal := RackPoints(g.Racks[g.Winner])
	res := &Result{Reason: reason, Stats: make([]PlayerStats, len(g.Racks)), Awards: g.awardsFor()}
	winnerScore := 0
	for seat, rack := range g.Racks {
		s := g.tallyAt(seat).PlayerStats
		s.TilesLeft = len(rack)
		if seat != g.Winner {
			diff := RackPoints(rack) - winnerTotal
			s.Score = -diff
			winnerScore += diff
		}
		res.Stats[seat] = s
	}
	res.Stats[g.Winner].Score = winnerScore
	return res
}
