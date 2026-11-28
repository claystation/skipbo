package game

import (
	"encoding/json"
	"math/rand"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestResultOnlyAfterTheGameEnds(t *testing.T) {
	g, _ := New(DefaultConfig(2), 1)
	if g.Result() != nil || g.ViewFor(0).Result != nil {
		t.Fatal("a running game must not have a result")
	}
}

func TestStatsCountMoves(t *testing.T) {
	g := fixture()
	g.Players[0].Stock = []Card{9, 1}
	g.Players[0].Hand = []Card{Wild, 2, 7}
	g.Players[1].Hand = []Card{5}
	g.Build[0] = nil

	mustOK(t, g.Play(0, Source{FromHand, 0}, 0)) // wild on an empty pile
	mustOK(t, g.Play(0, Source{FromHand, 0}, 0)) // 2
	mustOK(t, g.Discard(0, 0, 0))                // 7: nothing else could be played

	s := g.tallyFor(0)
	switch {
	case s.CardsPlayed != 2 || s.WildsPlayed != 1 || s.wildsOnEmpty != 1:
		t.Errorf("plays: %+v", s)
	case s.Discarded != 1 || s.MostInTurn != 2:
		t.Errorf("discard/turn: %+v", s)
	case s.coldTurns != 0:
		t.Errorf("a turn with plays is not cold: %+v", s)
	}
}

func TestColdTurnNeedsNoPossiblePlay(t *testing.T) {
	g := fixture()
	g.Players[0].Hand = []Card{5, 6}
	g.Players[0].Stock = []Card{9}
	g.Build[0] = []Card{1}
	g.Players[1].Hand = []Card{4}
	mustOK(t, g.Discard(0, 0, 0))
	if got := g.tallyFor(0).coldTurns; got != 1 {
		t.Fatalf("coldTurns = %d, want 1: nothing fit a pile", got)
	}

	// Choosing to discard while a play exists is not bad luck.
	g.Players[1].Hand = []Card{2, 8}
	g.Players[1].Stock = []Card{12}
	mustOK(t, g.Discard(1, 1, 0))
	if got := g.tallyFor(1).coldTurns; got != 0 {
		t.Fatalf("coldTurns = %d, want 0: a 2 could have been played", got)
	}
}

func TestStuckStockCard(t *testing.T) {
	g := fixture()
	g.Players[0].Stock = []Card{7, 7}
	g.Players[1].Hand = []Card{12, 12, 12}
	g.Players[0].Hand = []Card{12, 12, 12, 12, 12}
	for range 3 {
		mustOK(t, g.Discard(0, 0, 0))
		mustOK(t, g.Discard(1, 0, 0))
		g.Players[0].Hand = append(g.Players[0].Hand, 12)
		g.Players[1].Hand = append(g.Players[1].Hand, 12)
	}
	s := g.tallyFor(0)
	if s.stuckTurns != 3 || s.stuckCard != 7 {
		t.Fatalf("stuck = %d turns on %d, want 3 on 7", s.stuckTurns, s.stuckCard)
	}
}

func TestLongestRun(t *testing.T) {
	for _, tc := range []struct {
		pile []Card
		want int
	}{
		{nil, 0},
		{[]Card{5}, 1},
		{[]Card{9, 8, 7}, 3},
		{[]Card{3, 9, 8, 7, 2}, 3},
		{[]Card{9, Wild, 7}, 3},
		{[]Card{4, 5, 6}, 1},
		{[]Card{Wild, Wild, Wild}, 3},
		{[]Card{Wild, Wild, Wild, 5}, 4},
		{[]Card{Wild, 5, 4}, 3},
		{[]Card{3, Wild, 5, 4}, 3},                    // the wild stands for 6
		{[]Card{Wild, Wild, Wild, Wild, Wild, 11}, 5}, // the wilds alone make 5; only one can sit above an 11
		{slices.Repeat([]Card{Wild}, 13), 12},
		{[]Card{2, Wild, Wild}, 2}, // a wild cannot stand for 0
		{[]Card{9, Wild, Wild, 6, 5}, 5},
	} {
		if got := longestRun(tc.pile); got != tc.want {
			t.Errorf("longestRun(%v) = %d, want %d", tc.pile, got, tc.want)
		}
	}
}

// Every player gets a different award, in every game, whatever the stats look like.
func TestAwardsAreUniqueInRandomGames(t *testing.T) {
	games := 300
	if testing.Short() {
		games = 40
	}
	for players := MinPlayers; players <= MaxPlayers; players++ {
		for seed := int64(0); seed < int64(games); seed++ {
			g, err := New(DefaultConfig(players), seed)
			if err != nil {
				t.Fatal(err)
			}
			rng := rand.New(rand.NewSource(seed))
			for turns := 0; g.Winner == NoWinner; turns++ {
				if turns == maxTurns {
					t.Fatalf("no winner")
				}
				if g.ViewFor(0).Result != nil {
					t.Fatalf("%d players, seed %d: a running game sent a result", players, seed)
				}
				playBotTurn(t, g, rng)
			}
			res := g.Result()
			if len(res.Awards) != players || len(res.Stats) != players {
				t.Fatalf("%d players, seed %d: %d awards, %d stats", players, seed, len(res.Awards), len(res.Stats))
			}
			seen := map[string]bool{}
			for seat, a := range res.Awards {
				if a.ID == "" || seen[a.ID] {
					t.Fatalf("%d players, seed %d: seat %d award %q repeated or empty: %+v", players, seed, seat, a.ID, res.Awards)
				}
				seen[a.ID] = true
			}
			if res.Stats[g.Winner].StockPlayed != g.Config.StockSize {
				t.Fatalf("seed %d: winner played %d stock cards, want %d", seed, res.Stats[g.Winner].StockPlayed, g.Config.StockSize)
			}
			for seat, s := range res.Stats {
				if s.StockPlayed+len(g.Players[seat].Stock) != g.Config.StockSize || s.CardsPlayed < s.StockPlayed {
					t.Fatalf("seed %d seat %d: inconsistent stats %+v", seed, seat, s)
				}
			}
			if !reflect.DeepEqual(res, g.Result()) {
				t.Fatalf("seed %d: Result is not deterministic", seed)
			}
		}
	}
}

// With nothing to tell the players apart they still each get a different title.
func TestAwardsWhenEveryoneTies(t *testing.T) {
	g := fixture()
	g.Players[1].Stock = []Card{1}
	g.Players[1].Hand = []Card{12, 2}
	g.Current = 1
	mustOK(t, g.Play(1, Source{FromStock, 0}, 0))
	res := g.Result()
	if res.Awards[0].ID == res.Awards[1].ID {
		t.Fatalf("shared award: %+v", res.Awards)
	}
}

func TestFreshHandsOnlyCountsRealRefills(t *testing.T) {
	g := fixture()
	g.Players[0].Hand = []Card{1}
	g.Players[0].Stock = []Card{2, 9}
	g.Players[1].Hand = []Card{5}
	g.Draw = []Card{7, 7, 7, 7, 7}
	mustOK(t, g.Play(0, Source{FromHand, 0}, 0)) // empties the hand: refilled from the draw pile
	if got := g.tallyFor(0).bonusDraws; got != 1 {
		t.Fatalf("bonusDraws = %d, want 1", got)
	}

	// With nothing left to draw an empty hand stays empty and earns nothing.
	g = fixture()
	g.Players[0].Stock = []Card{2, 1}
	g.Players[1].Hand = []Card{5}
	mustOK(t, g.Play(0, Source{FromStock, 0}, 0))
	if got := g.tallyFor(0).bonusDraws; got != 0 {
		t.Fatalf("bonusDraws = %d, want 0 without a refill", got)
	}

	// Starting a turn with an empty hand and completing a pile from stock draws
	// cards too, but the player did not empty their hand by playing.
	g = fixture()
	g.Players[0].Stock = []Card{9, 12}
	g.Players[1].Hand = []Card{5}
	g.Build[0] = slices.Repeat([]Card{1}, 11) // only the length matters to the engine
	mustOK(t, g.Play(0, Source{FromStock, 0}, 0))
	if got := g.tallyFor(0).bonusDraws; got != 0 {
		t.Fatalf("bonusDraws = %d, want 0: the hand was not emptied by a hand play", got)
	}
}

func TestPassDoesNotCountAsStuck(t *testing.T) {
	g := fixture()
	g.Players[0].Stock = []Card{7, 7}
	g.Players[1].Hand = []Card{12}
	for range 3 {
		g.Current = 0
		mustOK(t, g.Pass(0)) // no hand, nothing to act on
	}
	if s := g.tallyFor(0); s.stuckTurns != 0 {
		t.Fatalf("stuckTurns = %d after passes, want 0", s.stuckTurns)
	}
}

func TestStuckWildIsStillSent(t *testing.T) {
	r := &Result{Stats: []PlayerStats{{}}, Awards: []Award{{ID: AwardStuck, Value: 3, Card: new(int)}}}
	b, err := json.Marshal(r.Awards[0])
	if err != nil || !strings.Contains(string(b), `"card":0`) {
		t.Fatalf("a stuck Skip-Bo must carry card 0: %s (%v)", b, err)
	}
}

func TestResultIsNotSharedWithTheGame(t *testing.T) {
	g := fixture()
	g.Players[1].Stock = []Card{1}
	g.Players[1].Hand = []Card{12, 2}
	g.Current = 1
	mustOK(t, g.Play(1, Source{FromStock, 0}, 0))
	v := g.ViewFor(0)
	v.Result.Awards[0].ID = "changed"
	v.Result.Stats[0].CardsPlayed = 99
	if again := g.ViewFor(0); again.Result.Awards[0].ID == "changed" || again.Result.Stats[0].CardsPlayed == 99 {
		t.Fatal("mutating a view's result changed the game")
	}
}

// So Close! and Bottom of the Pile depend on how far behind the loser really
// was, never on being the only or the best loser.
func TestSoCloseNeedsToBeClose(t *testing.T) {
	for _, tc := range []struct {
		left          int
		close, bottom bool
	}{
		{1, true, false},
		{7, true, false},
		{8, false, false},
		{14, false, false},
		{15, false, true},
		{25, false, true},
	} {
		all := []facts{
			{stockSize: 30, stockLeft: tc.left},
			{stockSize: 30, stockLeft: 0, winner: true},
		}
		if got := soClose(all, all[0]).strength > 0; got != tc.close {
			t.Errorf("%d left: so_close claimed = %v, want %v", tc.left, got, tc.close)
		}
		if got := bottomOfPile(all, all[0]).strength > 0; got != tc.bottom {
			t.Errorf("%d left: bottom_of_pile claimed = %v, want %v", tc.left, got, tc.bottom)
		}
		if soClose(all, all[1]).strength > 0 || bottomOfPile(all, all[1]).strength > 0 {
			t.Errorf("the winner must not claim a loser's award")
		}
	}
}

func TestResultCloneCopiesTheStuckCard(t *testing.T) {
	card := 7
	r := &Result{Stats: []PlayerStats{{}}, Awards: []Award{{ID: AwardStuck, Card: &card}}}
	c := r.clone()
	*c.Awards[0].Card = 1
	if card != 7 {
		t.Fatal("clone shares the card pointer with the original")
	}
}

// A title named for the best value never goes to a runner-up.
func TestMostAndFewestOnlyClaimTheBest(t *testing.T) {
	all := []facts{
		{tally: tally{PlayerStats: PlayerStats{WildsPlayed: 6, Discarded: 3}}},
		{tally: tally{PlayerStats: PlayerStats{WildsPlayed: 5, Discarded: 9}}},
		{tally: tally{PlayerStats: PlayerStats{WildsPlayed: 6, Discarded: 3}}},
	}
	wild := most(2, func(f facts) int { return f.WildsPlayed })
	clean := fewest(func(f facts) int { return f.Discarded })
	for i, want := range []float64{1, 0, 1} {
		if got := wild(all, all[i]).strength; got != want {
			t.Errorf("seat %d most wilds strength = %v, want %v", i, got, want)
		}
		if got := clean(all, all[i]).strength; got != want {
			t.Errorf("seat %d fewest discards strength = %v, want %v", i, got, want)
		}
	}
}

// Equally deserving players tie-break on who finished closer, not on the seat number.
func TestTiesGoToTheCloserFinisher(t *testing.T) {
	claims := make([][]claim, 3)
	for seat := range claims {
		claims[seat] = make([]claim, len(catalogue))
		claims[seat][0] = claim{strength: 1} // everyone tied for the first award
		for j := len(catalogue) - 4; j < len(catalogue); j++ {
			claims[seat][j] = claim{strength: fallbackStrength}
		}
	}
	if got := assign(claims, []int{0, 1, 2})[0]; got != 0 {
		t.Fatalf("first in order should take the tied award, got award %d", got)
	}
	pick := assign(claims, []int{2, 0, 1})
	if pick[2] != 0 || pick[0] == 0 || pick[1] == 0 {
		t.Fatalf("seat 2 is first in order and should hold award 0: %v", pick)
	}
}

func TestStuckStreakStartsOverAfterAStockPlay(t *testing.T) {
	g := fixture()
	g.Players[0].Stock = []Card{9, 9, 1} // the 1 is on top, then a 9
	g.Players[0].Hand = []Card{12, 12, 12, 12, 12}
	g.Players[1].Hand = []Card{12, 12, 12, 12, 12}
	mustOK(t, g.Play(0, Source{FromStock, 0}, 0)) // the 9 is now on top
	mustOK(t, g.Discard(0, 0, 0))                 // turn ends with the 9 showing: streak 1
	mustOK(t, g.Discard(1, 0, 0))
	mustOK(t, g.Discard(0, 0, 0)) // streak 2
	if s := g.tallyFor(0); s.stuckTurns != 2 || s.stuckCard != 9 {
		t.Fatalf("stuck = %d turns on %d, want 2 on 9", s.stuckTurns, s.stuckCard)
	}
}

// assign tries every combination, so it only suits a handful of seats and awards.
func TestAssignStaysCheap(t *testing.T) {
	if MaxPlayers > 4 || len(catalogue) > 30 {
		t.Fatalf("assign is factorial: %d seats and %d awards need a smarter search", MaxPlayers, len(catalogue))
	}
}
