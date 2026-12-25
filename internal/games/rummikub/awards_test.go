package rummikub

import (
	"math/rand"
	"reflect"
	"slices"
	"testing"

	"github.com/claystation/skipbo/internal/games/awards"
)

// awardSeats returns four seats that look alike: seat 0 is the seat under
// test, seat 1 is the winner and opened first, and nobody has any award
// claim worth mentioning. Tests change seat 0 (or the others) from there.
func awardSeats() []awardFacts {
	seat := func(opening, left, points int) awardFacts {
		return awardFacts{
			tally:      tally{PlayerStats: PlayerStats{TilesPlayed: 5}, openingTurn: opening},
			opened:     true,
			tilesLeft:  left,
			rackPoints: points,
		}
	}
	all := []awardFacts{seat(4, 9, 40), seat(2, 0, 0), seat(3, 9, 40), seat(4, 9, 40)}
	all[1].winner = true
	return all
}

// awardDefByID returns the catalogue entry with the given ID.
func awardDefByID(t *testing.T, id string) awardDef {
	t.Helper()
	for _, def := range catalogue {
		if def.id == id {
			return def
		}
	}
	t.Fatalf("no award %q in the catalogue", id)
	return awardDef{}
}

// awardOwner returns the ID that assignAwards gives to seat.
func awardOwner(all []awardFacts, seat int) string {
	return assignAwards(all)[seat].ID
}

// awardCases lists, for each award, a facts change that earns it for seat 0
// and one that just misses it.
var awardCases = []struct {
	name  string
	id    string
	earns bool
	edit  func(all []awardFacts)
}{
	{"table turner at the threshold", AwardTableTurner, true, func(a []awardFacts) { a[0].TilesMoved = 3 }},
	{"table turner one short", AwardTableTurner, false, func(a []awardFacts) { a[0].TilesMoved = 2 }},
	{"big drop at the threshold", AwardBigDrop, true, func(a []awardFacts) { a[0].MostInTurn = 5 }},
	{"big drop one short", AwardBigDrop, false, func(a []awardFacts) { a[0].MostInTurn = 4 }},
	{"grand opening at the threshold", AwardGrandOpening, true, func(a []awardFacts) { a[0].openingPoints = 40 }},
	{"grand opening one short", AwardGrandOpening, false, func(a []awardFacts) { a[0].openingPoints = 39 }},
	{"joker juggler plays a joker", AwardJokerJuggler, true, func(a []awardFacts) { a[0].JokersPlayed = 1 }},
	{"joker juggler plays none", AwardJokerJuggler, false, func(a []awardFacts) {}},
	{"long train at the threshold", AwardLongTrain, true, func(a []awardFacts) { a[0].longestRun = 6 }},
	{"long train one short", AwardLongTrain, false, func(a []awardFacts) { a[0].longestRun = 5 }},
	{"set dresser at the threshold", AwardSetDresser, true, func(a []awardFacts) { a[0].SetsLaid = 3 }},
	{"set dresser one short", AwardSetDresser, false, func(a []awardFacts) { a[0].SetsLaid = 2 }},
	{"on a roll at the threshold", AwardOnARoll, true, func(a []awardFacts) { a[0].longestStreak = 3 }},
	{"on a roll one short", AwardOnARoll, false, func(a []awardFacts) { a[0].longestStreak = 2 }},
	{"early bird alone on the lowest turn", AwardEarlyBird, true, func(a []awardFacts) { a[0].openingTurn = 1 }},
	{"early bird shares the lowest turn", AwardEarlyBird, false, func(a []awardFacts) { a[0].openingTurn = 2 }},
	{"almost there with one tile", AwardAlmostThere, true, func(a []awardFacts) { a[0].tilesLeft = 1 }},
	{"almost there with four tiles", AwardAlmostThere, false, func(a []awardFacts) { a[0].tilesLeft = 4 }},
	{"tile magnet at the threshold", AwardTileMagnet, true, func(a []awardFacts) { a[0].TilesDrawn = 5 }},
	{"tile magnet one short", AwardTileMagnet, false, func(a []awardFacts) { a[0].TilesDrawn = 4 }},
	{"joker hostage holds a joker", AwardJokerHostage, true, func(a []awardFacts) { a[0].jokersInRack = 1 }},
	{"joker hostage holds none", AwardJokerHostage, false, func(a []awardFacts) {}},
	{"heavy luggage at fifty", AwardHeavyLuggage, true, func(a []awardFacts) { a[0].rackPoints = 50 }},
	{"heavy luggage at forty-nine", AwardHeavyLuggage, false, func(a []awardFacts) { a[0].rackPoints = 49 }},
	{"late bloomer opens in turn five", AwardLateBloomer, true, func(a []awardFacts) { a[0].openingTurn = 5 }},
	{"late bloomer opens in turn four", AwardLateBloomer, false, func(a []awardFacts) { a[0].openingTurn = 4 }},
	{"late bloomer is beaten by the winner", AwardLateBloomer, false, func(a []awardFacts) {
		a[0].openingTurn = 5
		a[1].openingTurn = 6
	}},
	{"never joined has not opened", AwardNeverJoined, true, func(a []awardFacts) { a[0].opened = false }},
	{"never joined has opened", AwardNeverJoined, false, func(a []awardFacts) {}},
	{"wallflower played fewest", AwardWallflower, true, func(a []awardFacts) { a[0].TilesPlayed = 0 }},
	{"wallflower played more than the lowest", AwardWallflower, false, func(a []awardFacts) { a[0].TilesPlayed = 6 }},
}

func TestAwardEarnedAndMissed(t *testing.T) {
	for _, tc := range awardCases {
		t.Run(tc.name, func(t *testing.T) {
			all := awardSeats()
			tc.edit(all)
			claim := awardDefByID(t, tc.id).claim(all, all[0])
			owner := awardOwner(all, 0)
			if tc.earns {
				if claim.Strength <= 0 || owner != tc.id {
					t.Errorf("want %s: strength %v, seat 0 got %q", tc.id, claim.Strength, owner)
				}
			} else if claim.Strength != 0 || owner == tc.id {
				t.Errorf("want no %s: strength %v, seat 0 got %q", tc.id, claim.Strength, owner)
			}
		})
	}
}

// Every award in the catalogue has both cases in awardCases.
func TestAwardCasesCoverTheCatalogue(t *testing.T) {
	earned, missed := map[string]bool{}, map[string]bool{}
	for _, tc := range awardCases {
		if tc.earns {
			earned[tc.id] = true
		} else {
			missed[tc.id] = true
		}
	}
	for _, def := range catalogue {
		switch def.id {
		case AwardSteadyHand, AwardGoodSport, AwardCoolCustomer, AwardTableRegular:
			continue // fallbacks: covered by the distinct-ids tests
		}
		if !earned[def.id] || !missed[def.id] {
			t.Errorf("%s needs an earning and a missing case", def.id)
		}
	}
}

// Equally good claims go to the winner first, then to the lower rack total.
func TestAwardTieGoesToLowerRackTotal(t *testing.T) {
	all := awardSeats()
	all[0].TilesMoved, all[2].TilesMoved = 3, 3 // both seats earn table turner
	all[0].rackPoints, all[2].rackPoints = 20, 10
	got := assignAwards(all)
	if got[2].ID != AwardTableTurner {
		t.Errorf("seat 2 (lower rack total) got %q, want %s", got[2].ID, AwardTableTurner)
	}
	if got[0].ID == AwardTableTurner {
		t.Errorf("seat 0 (higher rack total) also got %s", AwardTableTurner)
	}
	if got[1].ID != AwardEarlyBird {
		t.Errorf("winner got %q, want %s", got[1].ID, AwardEarlyBird)
	}
}

// Nothing to tell the players apart: each still gets a different title.
func TestAwardsWhenEveryoneTies(t *testing.T) {
	all := make([]awardFacts, 4)
	for seat := range all {
		all[seat] = awardFacts{tally: tally{PlayerStats: PlayerStats{TilesPlayed: 5}, openingTurn: 3}, opened: true}
	}
	all[0].winner = true
	seen := map[string]bool{}
	for _, a := range assignAwards(all) {
		if seen[a.ID] {
			t.Fatalf("award %q given twice: %v", a.ID, assignAwards(all))
		}
		seen[a.ID] = true
	}
}

// awardBotSet finds a set the seat may lay from its rack, or nil.
func awardBotSet(rack []Tile, g *Game, seat int) []Tile {
	for size := 3; size <= 4; size++ {
		var found []Tile
		var walk func(start int, cur []Tile) bool
		walk = func(start int, cur []Tile) bool {
			if len(cur) == size {
				kind, points := Evaluate(cur)
				if kind == Invalid || (!g.Opened[seat] && points < g.Config.InitialMeld) {
					return false
				}
				found = slices.Clone(cur)
				return true
			}
			for i := start; i < len(rack); i++ {
				if walk(i+1, append(cur, rack[i])) {
					return true
				}
			}
			return false
		}
		if walk(0, nil) {
			return found
		}
	}
	return nil
}

// awardBotTurn plays one turn: a new set from the rack if it can, else a draw
// or, with an empty pool, a pass. Every move must be accepted.
func awardBotTurn(t *testing.T, g *Game, rng *rand.Rand) {
	t.Helper()
	seat := g.Current
	rack := slices.Clone(g.Racks[seat])
	rng.Shuffle(len(rack), func(i, j int) { rack[i], rack[j] = rack[j], rack[i] })
	var err error
	if set := awardBotSet(rack, g, seat); set != nil {
		err = g.Play(seat, append(cloneSets(g.Table), set))
	} else if len(g.Pool) > 0 {
		err = g.Draw(seat)
	} else {
		err = g.Pass(seat)
	}
	if err != nil {
		t.Fatalf("seat %d: move refused: %v", seat, err)
	}
	mustValidate(t, g)
}

// awardPlayOut plays bot turns until the game is over.
func awardPlayOut(t *testing.T, g *Game, rng *rand.Rand) {
	t.Helper()
	for turns := 0; g.Winner == NoWinner; turns++ {
		if turns == 5000 {
			t.Fatal("game did not end")
		}
		awardBotTurn(t, g, rng)
	}
}

// Random games: awards are always distinct and every viewer gets the same result.
func TestAwardsAreDistinctAndSharedInRandomGames(t *testing.T) {
	games := 60
	if testing.Short() {
		games = 8
	}
	for players := MinPlayers; players <= MaxPlayers; players++ {
		for seed := int64(0); seed < int64(games); seed++ {
			g, err := New(DefaultConfig(players), seed)
			if err != nil {
				t.Fatal(err)
			}
			awardPlayOut(t, g, rand.New(rand.NewSource(seed)))

			res := finished(t, g)
			if len(res.Awards) != players {
				t.Fatalf("%d players, seed %d: %d awards", players, seed, len(res.Awards))
			}
			seen := map[string]bool{}
			for seat, a := range res.Awards {
				if seen[a.ID] {
					t.Fatalf("%d players, seed %d: seat %d repeats %q: %+v", players, seed, seat, a.ID, res.Awards)
				}
				seen[a.ID] = true
			}
			want := g.ViewFor(0).Result
			for seat := -1; seat < players; seat++ {
				if got := g.ViewFor(seat).Result; !reflect.DeepEqual(got, want) {
					t.Fatalf("%d players, seed %d: viewer %d sees a different result", players, seed, seat)
				}
			}
			if !reflect.DeepEqual(g.result(), want) {
				t.Fatalf("seed %d: Result is not the same on a repeated call", seed)
			}
		}
	}
}

// awardExpectedValue is the number an award should show for a seat, read from
// the counters and racks of a finished game.
func awardExpectedValue(g *Game, seat int, id string) int {
	tl := g.tallyAt(seat)
	rack := g.Racks[seat]
	jokers := 0
	for _, t := range rack {
		if IsJoker(t) {
			jokers++
		}
	}
	switch id {
	case AwardTableTurner:
		return tl.TilesMoved
	case AwardBigDrop:
		return tl.MostInTurn
	case AwardGrandOpening:
		return tl.openingPoints
	case AwardJokerJuggler:
		return tl.JokersPlayed
	case AwardLongTrain:
		return tl.longestRun
	case AwardSetDresser:
		return tl.SetsLaid
	case AwardOnARoll:
		return tl.longestStreak
	case AwardEarlyBird, AwardLateBloomer:
		return tl.openingTurn
	case AwardAlmostThere, AwardNeverJoined:
		return len(rack)
	case AwardTileMagnet:
		return tl.TilesDrawn
	case AwardJokerHostage:
		return jokers
	case AwardHeavyLuggage:
		return RackPoints(rack)
	case AwardWallflower, AwardSteadyHand, AwardGoodSport, AwardCoolCustomer, AwardTableRegular:
		return tl.TilesPlayed
	}
	return -1
}

// End to end: a game played through the engine ends with awards that name
// catalogue entries and show the numbers the counters hold.
func TestAwardsEndToEndThroughAPlayedGame(t *testing.T) {
	g, err := New(DefaultConfig(4), 7)
	if err != nil {
		t.Fatal(err)
	}
	awardPlayOut(t, g, rand.New(rand.NewSource(7)))
	res := finished(t, g)
	inCatalogue := map[string]bool{}
	for _, def := range catalogue {
		inCatalogue[def.id] = true
	}
	for seat, a := range res.Awards {
		if !inCatalogue[a.ID] {
			t.Errorf("seat %d: unknown award %q", seat, a.ID)
		}
		if want := awardExpectedValue(g, seat, a.ID); a.Value != want {
			t.Errorf("seat %d: %s value %d, want %d", seat, a.ID, a.Value, want)
		}
	}
	if res.Awards[g.Winner].ID == "" {
		t.Error("winner has no award")
	}
}

// Assign is factorial, so four seats with every award claimable must stay instant.
func TestAwardCatalogueStaysCheap(t *testing.T) {
	if len(catalogue) > 30 {
		t.Fatalf("assign is factorial: %d awards need a smarter search", len(catalogue))
	}
	claims := make([][]awards.Claim, 4)
	order := []int{0, 1, 2, 3}
	for seat := range claims {
		claims[seat] = make([]awards.Claim, len(catalogue))
		for j := range catalogue {
			claims[seat][j] = awards.Claim{Strength: float64(j+1) / float64(len(catalogue))}
		}
	}
	pick := awards.Assign(claims, order)
	seen := map[int]bool{}
	for _, j := range pick {
		if seen[j] {
			t.Fatalf("award %d given twice: %v", j, pick)
		}
		seen[j] = true
	}
}
