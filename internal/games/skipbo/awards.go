package skipbo

import "slices"

// Result is the game-over recap: the counted stats plus one award per seat.
// It only exists once the game has a winner.
type Result struct {
	Stats  []PlayerStats `json:"stats"`  // indexed by seat
	Awards []Award       `json:"awards"` // indexed by seat; no two seats share an ID
}

// Award is the title a player earned. Clients own the wording: ID picks the
// title and Value the number in the reason text (for AwardStuck, Value is
// the number of turns and Card the stuck stock card, where 0 is a Skip-Bo).
type Award struct {
	ID    string `json:"id"`
	Value int    `json:"value"`
	Card  *int   `json:"card,omitempty"` // a pointer so that a Skip-Bo (0) is still sent
}

// Award IDs. The first group is the skill awards, the second the funny ones,
// the last are the participation fallbacks that keep every award unique.
const (
	AwardWildChild     = "wild_child"     // most Skip-Bo cards played
	AwardCleanDesk     = "clean_desk"     // fewest cards discarded
	AwardArchitect     = "architect"      // longest descending run on a discard pile
	AwardComboKing     = "combo_king"     // most plays in a single turn
	AwardFreshHands    = "fresh_hands"    // most emptied hands
	AwardPileCloser    = "pile_closer"    // most build piles completed
	AwardStockSprinter = "stock_sprinter" // most stock cards played
	AwardSoClose       = "so_close"       // non-winner with a quarter of the stock or less left
	AwardHoarder       = "hoarder"        // most cards on discard piles at the end
	AwardLeaningTower  = "leaning_tower"  // deepest discard pile
	AwardColdHands     = "cold_hands"     // most turns with nothing to play
	AwardDragonsHoard  = "dragons_hoard"  // most wilds still in hand at the end
	AwardDiscardDumper = "discard_dumper" // most cards discarded
	AwardStockSlacker  = "stock_slacker"  // fewest stock cards played
	AwardNothingToSee  = "nothing_to_see" // fewest cards played
	AwardStuck         = "stuck"          // the same stock card on top for the most turns
	AwardWildOnAOne    = "wild_on_a_one"  // most wilds spent on an empty build pile
	AwardBottomOfPile  = "bottom_of_pile" // furthest behind, with half the stock or more left
	AwardSteadyHand    = "steady_hand"    // fallback
	AwardGoodSport     = "good_sport"     // fallback
	AwardCoolCustomer  = "cool_customer"  // fallback
	AwardTableRegular  = "table_regular"  // fallback
)

const (
	fallbackStrength    = 0.001 // below any real claim
	minAssignmentMargin = 1e-9  // totals closer than this count as ties
)

// facts is everything an award can look at for one seat once the game is over.
type facts struct {
	tally
	winner       bool
	stockSize    int // cards each player started with
	stockLeft    int
	discardCards int // cards sitting on discard piles
	deepest      int // size of the biggest discard pile
	run          int // longest descending run on any discard pile
	wildsInHand  int
}

// claim says how strongly a seat deserves an award: 0 means not at all, 1 is
// the clear best. value is the number shown in the reason text.
type claim struct {
	strength float64
	value    int
}

type awardDef struct {
	id    string
	claim func(all []facts, f facts) claim
}

// catalogue lists the awards in tie-break order: when two assignments are
// equally good, the one using awards earlier in this list wins.
var catalogue = []awardDef{
	{AwardWildChild, most(2, func(f facts) int { return f.WildsPlayed })},
	{AwardComboKing, most(4, func(f facts) int { return f.MostInTurn })},
	{AwardPileCloser, most(1, func(f facts) int { return f.PilesCompleted })},
	{AwardFreshHands, most(2, func(f facts) int { return f.bonusDraws })},
	{AwardArchitect, most(3, func(f facts) int { return f.run })},
	{AwardStockSprinter, most(1, func(f facts) int { return f.StockPlayed })},
	{AwardCleanDesk, fewest(func(f facts) int { return f.Discarded })},
	{AwardSoClose, soClose},
	{AwardHoarder, most(4, func(f facts) int { return f.discardCards })},
	{AwardLeaningTower, most(4, func(f facts) int { return f.deepest })},
	{AwardColdHands, most(2, func(f facts) int { return f.coldTurns })},
	{AwardDragonsHoard, most(1, func(f facts) int { return f.wildsInHand })},
	{AwardDiscardDumper, most(5, func(f facts) int { return f.Discarded })},
	{AwardStuck, most(3, func(f facts) int { return f.stuckTurns })},
	{AwardWildOnAOne, most(1, func(f facts) int { return f.wildsOnEmpty })},
	{AwardBottomOfPile, bottomOfPile},
	{AwardStockSlacker, fewest(func(f facts) int { return f.StockPlayed })},
	{AwardNothingToSee, fewest(func(f facts) int { return f.CardsPlayed })},
	{AwardSteadyHand, fallback},
	{AwardGoodSport, fallback},
	{AwardCoolCustomer, fallback},
	{AwardTableRegular, fallback},
}

// extent returns the lowest and highest value of get over the players.
func extent(all []facts, get func(facts) int) (lo, hi int) {
	lo, hi = get(all[0]), get(all[0])
	for _, o := range all[1:] {
		lo, hi = min(lo, get(o)), max(hi, get(o))
	}
	return lo, hi
}

// most claims the award for whoever has the highest value (all of them, on a
// tie), provided it reaches atLeast so that "most wilds" is never given for a
// single wild.
func most(atLeast int, get func(facts) int) func([]facts, facts) claim {
	return func(all []facts, f facts) claim {
		_, top := extent(all, get)
		v := get(f)
		if v < atLeast || v < top { // only the best (or a tie for best) can wear the title
			return claim{value: v}
		}
		return claim{strength: 1, value: v}
	}
}

// fewest claims the award for whoever has the lowest value, but only when the
// players actually differ: a four-way tie on zero is not an achievement.
func fewest(get func(facts) int) func([]facts, facts) claim {
	return func(all []facts, f facts) claim {
		lo, hi := extent(all, get)
		v := get(f)
		if hi == lo || v > lo {
			return claim{value: v}
		}
		return claim{strength: 1, value: v}
	}
}

// soClose goes to the non-winner who came closest, but only a player who
// really was close: at most a quarter of the starting stock left. It never
// overlaps with bottomOfPile, which needs at least half.
func soClose(_ []facts, f facts) claim {
	limit := f.stockSize / 4
	if f.winner || f.stockLeft > limit {
		return claim{value: f.stockLeft}
	}
	return claim{strength: float64(limit-f.stockLeft+1) / float64(limit+1), value: f.stockLeft}
}

// bottomOfPile goes to the non-winner who finished furthest behind, provided
// they still held at least half of their starting stock.
func bottomOfPile(all []facts, f facts) claim {
	if f.winner || f.stockLeft*2 < f.stockSize {
		return claim{value: f.stockLeft}
	}
	top := 0
	for _, o := range all {
		if !o.winner {
			top = max(top, o.stockLeft)
		}
	}
	if top == 0 {
		return claim{value: f.stockLeft}
	}
	return claim{strength: float64(f.stockLeft) / float64(top), value: f.stockLeft}
}

// fallback is a participation title with a tiny claim, so every player can
// always be given a distinct award, however close the game was.
func fallback(_ []facts, f facts) claim {
	return claim{strength: fallbackStrength, value: f.CardsPlayed}
}

// Result returns the stats and awards of a finished game, or nil while the
// game is still running. It is a pure function of the final state, so every
// call (one per recipient) returns the same value, and the caller owns it.
func (g *Game) Result() *Result {
	if g.Winner == NoWinner {
		return nil
	}
	return g.computeResult()
}

// computeResult builds the stats and awards. Awards are handed out so that no
// two players share one: it picks the assignment with the highest total claim
// strength, and breaks ties in favour of whoever finished closest to winning,
// then lower seats and earlier awards, so the outcome is the same for every
// client and every call.
func (g *Game) computeResult() *Result {
	all := make([]facts, len(g.Players))
	stats := make([]PlayerStats, len(g.Players))
	for i := range g.Players {
		p := &g.Players[i]
		f := facts{tally: g.tallyAt(i), winner: i == g.Winner, stockSize: g.Config.StockSize, stockLeft: len(p.Stock)}
		for _, d := range p.Discard {
			f.discardCards += len(d)
			f.deepest = max(f.deepest, len(d))
			f.run = max(f.run, longestRun(d))
		}
		for _, c := range p.Hand {
			if c == Wild {
				f.wildsInHand++
			}
		}
		all[i] = f
		stats[i] = f.PlayerStats
	}

	claims := make([][]claim, len(all)) // claims[seat][award]
	for i, f := range all {
		claims[i] = make([]claim, len(catalogue))
		for j, def := range catalogue {
			claims[i][j] = def.claim(all, f)
		}
	}
	// Ties go to whoever finished closest to winning, then to the lower seat.
	order := make([]int, len(all))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return all[a].stockLeft - all[b].stockLeft })
	pick := assign(claims, order)
	awards := make([]Award, len(all))
	for i, j := range pick {
		a := Award{ID: catalogue[j].id, Value: claims[i][j].value}
		if a.ID == AwardStuck {
			card := all[i].stuckCard
			a.Card = &card
		}
		awards[i] = a
	}
	return &Result{Stats: stats, Awards: awards}
}

// assign chooses one distinct award per seat with the highest total strength.
// Of equally good assignments it returns the first found, trying seats in the
// given order (see computeResult) and awards in catalogue order. The search is
// factorial, which is instant for MaxPlayers seats and fewer than 30 awards
// (it only looks at awards a seat has a claim to); TestAssignStaysCheap pins
// those sizes.
func assign(claims [][]claim, order []int) []int {
	n := len(claims)
	// Only awards a seat has some claim to can be part of the best assignment:
	// the fallbacks always have one and there are at least as many as seats.
	options := make([][]int, n)
	for seat, cs := range claims {
		for j, c := range cs {
			if c.strength > 0 {
				options[seat] = append(options[seat], j)
			}
		}
	}
	best, cur := make([]int, n), make([]int, n)
	bestTotal := -1.0
	used := make([]bool, len(catalogue))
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
			walk(k+1, total+claims[seat][j].strength)
			used[j] = false
		}
	}
	walk(0, 0)
	return best
}

// longestRun is the longest stretch of a discard pile (bottom to top) that
// counts down by one card at a time, like 9, 8, 7, which a player can later
// play out in order. A wild fits anywhere and stands for the number the run
// needs next; a run that starts with wilds can continue with any number.
func longestRun(pile []Card) int {
	best := 0
	for i := range pile { // every start, so a wild can join the card after it
		best = max(best, runFrom(pile[i:]))
	}
	return best
}

// runFrom is the length of the longest run that begins at pile[0]. A card
// that cannot join (or squeezes a wild prefix) ends it, but the part before it
// still counts.
func runFrom(pile []Card) int {
	if len(pile) == 0 {
		return 0
	}
	run, best := 1, 1
	free := pile[0] == Wild  // the run so far is only wilds, so any number may follow
	next := int(pile[0]) - 1 // otherwise the number the next card must have
	for _, c := range pile[1:] {
		switch {
		case free && c == Wild:
			run = min(run+1, MaxValue) // a run cannot count down from more than 12
		case free:
			// The wilds before c stand for c+1, c+2, ...; none can go past 12.
			run, free, next = min(run, MaxValue-int(c))+1, false, int(c)-1
		case next >= 1 && (c == Wild || int(c) == next):
			run, next = run+1, next-1
		default:
			return best
		}
		best = max(best, run)
	}
	return best
}
