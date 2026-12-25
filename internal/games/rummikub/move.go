package rummikub

import (
	"errors"
	"fmt"
	"slices"
)

// Errors returned for illegal moves. Their texts are shown to players.
var (
	ErrGameOver    = errors.New("the game is over")
	ErrBadPlayer   = errors.New("there is no such player")
	ErrNotYourTurn = errors.New("it is not your turn")
	// ErrTileUnavailable deliberately does not say where the tile is, so a
	// client cannot probe the pool or other racks.
	ErrTileUnavailable = errors.New("you can only use tiles from the table and your own rack, each of them once")
	ErrTileMissing     = errors.New("every tile that was on the table must stay on the table")
	ErrNothingPlayed   = errors.New("you must play at least one tile from your rack")
	ErrInvalidSet      = errors.New("every set on the table must be a valid group or run")
	ErrOpenFirst       = errors.New("you cannot change the sets on the table until you have made your first play")
	// ErrOpeningTooLow is matched with errors.Is; the returned error names the configured minimum.
	ErrOpeningTooLow = errors.New("your first play is not worth enough points")
	ErrPoolEmpty     = errors.New("there are no tiles left to draw")
	ErrMustDraw      = errors.New("you can only pass when there are no tiles left to draw")
)

// openingTooLowError is ErrOpeningTooLow with the configured minimum in its text.
type openingTooLowError struct{ min int }

func (e openingTooLowError) Error() string {
	return fmt.Sprintf("your first play must be worth at least %d points", e.min)
}

func (e openingTooLowError) Unwrap() error { return ErrOpeningTooLow }

// jokerRackPoints is what a joker left in a rack counts.
const jokerRackPoints = 30

// RackPoints is the total of the tiles left in a rack.
func RackPoints(rack []Tile) int {
	total := 0
	for _, t := range rack {
		if IsJoker(t) {
			total += jokerRackPoints
		} else {
			total += Value(t)
		}
	}
	return total
}

// checkTurn reports why seat may not move now, or nil if it may.
func (g *Game) checkTurn(seat int) error {
	switch {
	case g.Winner != NoWinner:
		return ErrGameOver
	case seat < 0 || seat >= len(g.Racks):
		return ErrBadPlayer
	case seat != g.Current:
		return ErrNotYourTurn
	}
	return nil
}

// Play replaces the table with sets, the complete new table, and ends the
// turn. The tiles that were not on the table yet come from the player's rack;
// emptying it wins at once and leaves Current on the winner.
func (g *Game) Play(seat int, sets [][]Tile) error {
	if err := g.checkTurn(seat); err != nil {
		return err
	}
	if err := g.checkTable(seat, sets); err != nil {
		return err
	}
	g.applyPlay(seat, sets)
	return nil
}

// checkTable reports why seat may not turn the table into sets, or nil if it may.
func (g *Game) checkTable(seat int, sets [][]Tile) error {
	if err := g.checkTiles(seat, sets); err != nil {
		return err
	}
	for _, set := range sets {
		if kind, _ := Evaluate(set); kind == Invalid {
			return ErrInvalidSet
		}
	}
	if !g.Opened[seat] {
		return g.checkOpening(sets)
	}
	return nil
}

// checkTiles checks that sets use every table tile and at least one tile from
// the seat's rack, each once, and nothing else. Jokers get no special
// treatment, which is what lets them move freely (house rule); a stricter
// joker rule belongs here.
func (g *Game) checkTiles(seat int, sets [][]Tile) error {
	var available [TileCount]bool
	onTable := 0
	for _, set := range g.Table {
		onTable += len(set)
		for _, t := range set {
			available[t] = true
		}
	}
	var inRack [TileCount]bool
	for _, t := range g.Racks[seat] {
		available[t] = true
		inRack[t] = true
	}

	fromTable, fromRack := 0, 0
	for _, set := range sets {
		for _, t := range set {
			if !Valid(t) || !available[t] {
				return ErrTileUnavailable
			}
			available[t] = false
			if inRack[t] {
				fromRack++
			} else {
				fromTable++
			}
		}
	}
	switch {
	case fromTable < onTable:
		return ErrTileMissing
	case fromRack == 0:
		return ErrNothingPlayed
	}
	return nil
}

// checkOpening checks a first play: every old set is still there unchanged and
// the new sets reach the initial meld. It relies on checkTiles: as no tile is
// used twice, an old set matches at most one new set, and once all old sets are
// matched the others hold rack tiles only.
func (g *Game) checkOpening(sets [][]Tile) error {
	kept, points := 0, 0
	for _, set := range sets {
		if slices.ContainsFunc(g.Table, func(old []Tile) bool { return slices.Equal(old, set) }) {
			kept++
			continue
		}
		_, p := Evaluate(set)
		points += p
	}
	switch {
	case kept < len(g.Table):
		return ErrOpenFirst
	case points < g.Config.InitialMeld:
		return openingTooLowError{g.Config.InitialMeld}
	}
	return nil
}

// applyPlay carries out a play that checkTable accepted.
func (g *Game) applyPlay(seat int, sets [][]Tile) {
	g.countPlay(seat, sets)
	var onTable [TileCount]bool
	table := make([][]Tile, len(sets))
	for i, set := range sets {
		table[i] = slices.Clone(set)
		for _, t := range set {
			onTable[t] = true
		}
	}
	g.Table = table
	g.Racks[seat] = slices.DeleteFunc(g.Racks[seat], func(t Tile) bool { return onTable[t] })
	g.Opened[seat] = true
	g.passes = 0
	if len(g.Racks[seat]) == 0 {
		g.Winner = seat
		return
	}
	g.endTurn()
}

// Draw moves one tile from the pool to the player's rack and ends the turn.
func (g *Game) Draw(seat int) error {
	if err := g.checkTurn(seat); err != nil {
		return err
	}
	if len(g.Pool) == 0 {
		return ErrPoolEmpty
	}
	g.countDraw(seat)
	g.Racks[seat] = append(g.Racks[seat], take(&g.Pool, 1)...)
	g.endTurn()
	return nil
}

// Pass ends the turn of a player who cannot draw because the pool is empty.
// When every player passes in a row the game is blocked and ends.
func (g *Game) Pass(seat int) error {
	if err := g.checkTurn(seat); err != nil {
		return err
	}
	if len(g.Pool) > 0 {
		return ErrMustDraw
	}
	g.countPass(seat)
	g.passes++
	if g.passes >= len(g.Racks) {
		g.Winner = g.blockedWinner()
		return nil
	}
	g.endTurn()
	return nil
}

// blockedWinner picks the winner of a blocked game: the lowest rack total, then
// the fewest tiles, then the first seat counting from the starting player (house rule).
func (g *Game) blockedWinner() int {
	best := g.First
	for i := 1; i < len(g.Racks); i++ {
		seat := (g.First + i) % len(g.Racks)
		points, bestPoints := RackPoints(g.Racks[seat]), RackPoints(g.Racks[best])
		if points < bestPoints || points == bestPoints && len(g.Racks[seat]) < len(g.Racks[best]) {
			best = seat
		}
	}
	return best
}

func (g *Game) endTurn() { g.Current = (g.Current + 1) % len(g.Racks) }
