package skipbo

// PlayerStats are the per-player numbers shown on the game-over screen. They
// are counted by the engine as moves are applied.
type PlayerStats struct {
	CardsPlayed    int `json:"cardsPlayed"`    // cards moved onto build piles, from any source
	StockPlayed    int `json:"stockPlayed"`    // of those, taken from the stock pile
	Discarded      int `json:"discarded"`      // cards put on discard piles
	WildsPlayed    int `json:"wildsPlayed"`    // Skip-Bo cards played
	PilesCompleted int `json:"pilesCompleted"` // build piles this player took to 12
	MostInTurn     int `json:"mostInTurn"`     // most build-pile plays in a single turn
}

// tally is everything counted while the game runs. The first fields are shown
// to clients as PlayerStats; the rest only feed the awards.
type tally struct {
	PlayerStats
	wildsOnEmpty int // wilds played onto an empty build pile
	bonusDraws   int // times the hand was emptied by playing, earning a fresh hand
	coldTurns    int // turns that ended in a discard with no play available at all
	stuckTurns   int // longest run of own turns with the same stock card on top
	stuckCard    int // the card that was stuck for stuckTurns turns

	// Per-turn and per-streak bookkeeping.
	turnPlays   int
	playedStock bool // played a stock card this turn
	stuckStreak int
}

// tallyFor returns the counters of a seat, creating them on first use so a
// Game assembled by hand (as tests do) still counts.
func (g *Game) tallyFor(seat int) *tally {
	if len(g.tallies) < len(g.Players) {
		g.tallies = append(g.tallies, make([]tally, len(g.Players)-len(g.tallies))...)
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

// recordPlay counts one card moved onto a build pile.
func (g *Game) recordPlay(seat int, from SourceKind, card Card, onEmpty, completed bool) {
	t := g.tallyFor(seat)
	t.CardsPlayed++
	t.turnPlays++
	t.MostInTurn = max(t.MostInTurn, t.turnPlays)
	if from == FromStock {
		t.StockPlayed++
		t.playedStock = true
	}
	if card == Wild {
		t.WildsPlayed++
		if onEmpty {
			t.wildsOnEmpty++
		}
	}
	if completed {
		t.PilesCompleted++
	}
}

// closeTurn ends the bookkeeping of the current player's turn. discarded is
// false for a pass (an empty hand, nothing to act on), which neither extends
// nor breaks a stuck streak unless the player played from stock first. cold
// is true when the turn ends in a discard although nothing could be played.
func (g *Game) closeTurn(seat int, discarded, cold bool) {
	t := g.tallyFor(seat)
	if cold {
		t.coldTurns++
	}
	// The winner's last turn is never closed: the game ends on the winning play.
	// The streak counts consecutive turns that ended with the same stock card on
	// top. A turn that played from stock exposed a new card, so it starts at 1.
	if n := len(g.Players[seat].Stock); n > 0 && (discarded || t.playedStock) {
		if t.playedStock {
			t.stuckStreak = 1
		} else {
			t.stuckStreak++
		}
		if t.stuckStreak > t.stuckTurns { // ties keep the first streak
			t.stuckTurns, t.stuckCard = t.stuckStreak, int(g.Players[seat].Stock[n-1])
		}
	}
	t.turnPlays, t.playedStock = 0, false
}

// canPlayAny reports whether the player has at least one legal play right now.
func (g *Game) canPlayAny(p *Player) bool {
	fitsSomewhere := func(c Card) bool {
		for _, b := range g.Build {
			if fits(c, b) {
				return true
			}
		}
		return false
	}
	for _, c := range p.Hand {
		if fitsSomewhere(c) {
			return true
		}
	}
	if n := len(p.Stock); n > 0 && fitsSomewhere(p.Stock[n-1]) {
		return true
	}
	for _, d := range p.Discard {
		if n := len(d); n > 0 && fitsSomewhere(d[n-1]) {
			return true
		}
	}
	return false
}
