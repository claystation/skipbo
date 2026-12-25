package rummikub

import (
	"cmp"
	"math"
	"slices"

	"github.com/claystation/skipbo/internal/games/awards"
)

// Award IDs. Clients own the wording; the IDs are part of the protocol.
const (
	AwardTableTurner  = "table_turner"  // most table tiles rearranged
	AwardBigDrop      = "big_drop"      // most tiles in one turn
	AwardGrandOpening = "grand_opening" // highest opening play
	AwardJokerJuggler = "joker_juggler" // most jokers played
	AwardLongTrain    = "long_train"    // longest run made or extended
	AwardSetDresser   = "set_dresser"   // most sets laid
	AwardOnARoll      = "on_a_roll"     // longest streak of turns with a play
	AwardEarlyBird    = "early_bird"    // opened in the lowest own turn, uniquely
	AwardAlmostThere  = "almost_there"  // not the winner, 1-3 tiles left
	AwardTileMagnet   = "tile_magnet"   // most tiles drawn
	AwardJokerHostage = "joker_hostage" // jokers left on the rack
	AwardHeavyLuggage = "heavy_luggage" // not the winner, highest rack total
	AwardLateBloomer  = "late_bloomer"  // not the winner, opened last, in own turn 5 or later
	AwardNeverJoined  = "never_joined"  // never opened
	AwardWallflower   = "wallflower"    // fewest tiles played
	AwardSteadyHand   = "steady_hand"   // fallback
	AwardGoodSport    = "good_sport"    // fallback
	AwardCoolCustomer = "cool_customer" // fallback
	AwardTableRegular = "table_regular" // fallback
)

// Thresholds an award needs before anyone can earn it.
const (
	minTilesRearranged = 3
	minTilesInOneTurn  = 5
	minOpeningPoints   = 40
	minRun             = 6
	minSets            = 3
	minStreak          = 3
	minDrawn           = 5
	minHeavyRack       = 50
	lateBloomerTurn    = 5
	maxAlmostTiles     = 3
)

// awardFacts is everything an award can look at for one seat once the game is
// over. It holds counts and rack totals, never the tiles of a rack.
type awardFacts struct {
	tally
	winner       bool
	opened       bool
	tilesLeft    int // tiles on the rack
	rackPoints   int // RackPoints of the rack
	jokersInRack int
}

type awardDef struct {
	id    string
	claim func(all []awardFacts, f awardFacts) awards.Claim
}

// catalogue lists the awards in tie-break order: when two assignments are
// equally good, the one using awards earlier in this list wins.
var catalogue = []awardDef{
	{AwardTableTurner, awards.Most(minTilesRearranged, func(f awardFacts) int { return f.TilesMoved })},
	{AwardBigDrop, awards.Most(minTilesInOneTurn, func(f awardFacts) int { return f.MostInTurn })},
	{AwardGrandOpening, awards.Most(minOpeningPoints, func(f awardFacts) int { return f.openingPoints })},
	{AwardJokerJuggler, awards.Most(1, func(f awardFacts) int { return f.JokersPlayed })},
	{AwardLongTrain, awards.Most(minRun, func(f awardFacts) int { return f.longestRun })},
	{AwardSetDresser, awards.Most(minSets, func(f awardFacts) int { return f.SetsLaid })},
	{AwardOnARoll, awards.Most(minStreak, func(f awardFacts) int { return f.longestStreak })},
	{AwardEarlyBird, earlyBird},
	{AwardAlmostThere, almostThere},
	{AwardTileMagnet, awards.Most(minDrawn, func(f awardFacts) int { return f.TilesDrawn })},
	{AwardJokerHostage, awards.Most(1, func(f awardFacts) int { return f.jokersInRack })},
	{AwardHeavyLuggage, heavyLuggage},
	{AwardLateBloomer, lateBloomer},
	{AwardNeverJoined, neverJoined},
	{AwardWallflower, awards.Fewest(func(f awardFacts) int { return f.TilesPlayed })},
	{AwardSteadyHand, fallback},
	{AwardGoodSport, fallback},
	{AwardCoolCustomer, fallback},
	{AwardTableRegular, fallback},
}

// openingTurns returns the lowest and highest opening turn among the seats
// that opened, and how many seats opened on each of them.
func openingTurns(all []awardFacts) (lo, hi, atLo, atHi int) {
	lo = math.MaxInt
	for _, o := range all {
		if !o.opened {
			continue
		}
		switch {
		case o.openingTurn < lo:
			lo, atLo = o.openingTurn, 1
		case o.openingTurn == lo:
			atLo++
		}
		switch {
		case o.openingTurn > hi:
			hi, atHi = o.openingTurn, 1
		case o.openingTurn == hi:
			atHi++
		}
	}
	return lo, hi, atLo, atHi
}

// earlyBird goes to the one seat that opened in the lowest own turn. A tie for
// the earliest opening gives nobody the title.
func earlyBird(all []awardFacts, f awardFacts) awards.Claim {
	lo, _, atLo, _ := openingTurns(all)
	if !f.opened || f.openingTurn != lo || atLo != 1 {
		return awards.Claim{Value: f.openingTurn}
	}
	return awards.Claim{Strength: 1, Value: f.openingTurn}
}

// lateBloomer goes to every non-winner who opened in the highest opening turn
// of the game, provided that turn is lateBloomerTurn or later.
func lateBloomer(all []awardFacts, f awardFacts) awards.Claim {
	_, hi, _, _ := openingTurns(all)
	if f.winner || !f.opened || f.openingTurn != hi || hi < lateBloomerTurn {
		return awards.Claim{Value: f.openingTurn}
	}
	return awards.Claim{Strength: 1, Value: f.openingTurn}
}

// almostThere goes to a non-winner with one to three tiles left. The closer
// to going out, the stronger the claim.
func almostThere(_ []awardFacts, f awardFacts) awards.Claim {
	if f.winner || f.tilesLeft < 1 || f.tilesLeft > maxAlmostTiles {
		return awards.Claim{Value: f.tilesLeft}
	}
	return awards.Claim{Strength: 1 / float64(f.tilesLeft), Value: f.tilesLeft}
}

// heavyLuggage goes to the non-winner with the highest rack total, provided it
// reaches minHeavyRack points.
func heavyLuggage(all []awardFacts, f awardFacts) awards.Claim {
	top := 0
	for _, o := range all {
		if !o.winner {
			top = max(top, o.rackPoints)
		}
	}
	if f.winner || f.rackPoints < minHeavyRack || f.rackPoints < top {
		return awards.Claim{Value: f.rackPoints}
	}
	return awards.Claim{Strength: 1, Value: f.rackPoints}
}

// neverJoined goes to every seat that never made an opening play. Its value is
// the number of tiles it still holds.
func neverJoined(_ []awardFacts, f awardFacts) awards.Claim {
	if f.opened {
		return awards.Claim{Value: f.tilesLeft}
	}
	return awards.Claim{Strength: 1, Value: f.tilesLeft}
}

// fallback is a participation title with a tiny claim, so every seat can
// always be given a distinct award, however close the game was.
func fallback(_ []awardFacts, f awardFacts) awards.Claim {
	return awards.Claim{Strength: awards.FallbackStrength, Value: f.TilesPlayed}
}

// gatherFacts collects the award facts of every seat. It reads the game and
// writes nothing.
func (g *Game) gatherFacts() []awardFacts {
	all := make([]awardFacts, len(g.Racks))
	for seat, rack := range g.Racks {
		f := awardFacts{
			tally:      g.tallyAt(seat),
			winner:     seat == g.Winner,
			opened:     seat < len(g.Opened) && g.Opened[seat],
			tilesLeft:  len(rack),
			rackPoints: RackPoints(rack),
		}
		for _, t := range rack {
			if IsJoker(t) {
				f.jokersInRack++
			}
		}
		all[seat] = f
	}
	return all
}

// awardsFor gives every seat its award for a finished game. Ties between equally
// good assignments go to the winner, then to the lower rack total, then to the
// lower seat.
func (g *Game) awardsFor() []Award {
	return assignAwards(g.gatherFacts())
}

// assignAwards picks one distinct award per seat from the facts of a finished game.
func assignAwards(all []awardFacts) []Award {
	claims := make([][]awards.Claim, len(all)) // claims[seat][award]
	for seat, f := range all {
		claims[seat] = make([]awards.Claim, len(catalogue))
		for j, def := range catalogue {
			claims[seat][j] = def.claim(all, f)
		}
	}
	order := make([]int, len(all))
	for seat := range order {
		order[seat] = seat
	}
	slices.SortStableFunc(order, func(a, b int) int {
		if all[a].winner != all[b].winner {
			if all[a].winner {
				return -1
			}
			return 1
		}
		return cmp.Compare(all[a].rackPoints, all[b].rackPoints)
	})
	pick := awards.Assign(claims, order)
	out := make([]Award, len(all))
	for seat, j := range pick {
		out[seat] = Award{ID: catalogue[j].id, Value: claims[seat][j].Value}
	}
	return out
}
