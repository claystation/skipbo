package skipbo

import (
	"slices"

	"github.com/claystation/skipbo/internal/games/awards"
)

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

type awardDef struct {
	id    string
	claim func(all []facts, f facts) awards.Claim
}

// catalogue lists the awards in tie-break order: when two assignments are
// equally good, the one using awards earlier in this list wins.
var catalogue = []awardDef{
	{AwardWildChild, awards.Most(2, func(f facts) int { return f.WildsPlayed })},
	{AwardComboKing, awards.Most(4, func(f facts) int { return f.MostInTurn })},
	{AwardPileCloser, awards.Most(1, func(f facts) int { return f.PilesCompleted })},
	{AwardFreshHands, awards.Most(2, func(f facts) int { return f.bonusDraws })},
	{AwardArchitect, awards.Most(3, func(f facts) int { return f.run })},
	{AwardStockSprinter, awards.Most(1, func(f facts) int { return f.StockPlayed })},
	{AwardCleanDesk, awards.Fewest(func(f facts) int { return f.Discarded })},
	{AwardSoClose, soClose},
	{AwardHoarder, awards.Most(4, func(f facts) int { return f.discardCards })},
	{AwardLeaningTower, awards.Most(4, func(f facts) int { return f.deepest })},
	{AwardColdHands, awards.Most(2, func(f facts) int { return f.coldTurns })},
	{AwardDragonsHoard, awards.Most(1, func(f facts) int { return f.wildsInHand })},
	{AwardDiscardDumper, awards.Most(5, func(f facts) int { return f.Discarded })},
	{AwardStuck, awards.Most(3, func(f facts) int { return f.stuckTurns })},
	{AwardWildOnAOne, awards.Most(1, func(f facts) int { return f.wildsOnEmpty })},
	{AwardBottomOfPile, bottomOfPile},
	{AwardStockSlacker, awards.Fewest(func(f facts) int { return f.StockPlayed })},
	{AwardNothingToSee, awards.Fewest(func(f facts) int { return f.CardsPlayed })},
	{AwardSteadyHand, fallback},
	{AwardGoodSport, fallback},
	{AwardCoolCustomer, fallback},
	{AwardTableRegular, fallback},
}

// soClose goes to the non-winner who came closest, but only a player who
// really was close: at most a quarter of the starting stock left. It never
// overlaps with bottomOfPile, which needs at least half.
func soClose(_ []facts, f facts) awards.Claim {
	limit := f.stockSize / 4
	if f.winner || f.stockLeft > limit {
		return awards.Claim{Value: f.stockLeft}
	}
	return awards.Claim{Strength: float64(limit-f.stockLeft+1) / float64(limit+1), Value: f.stockLeft}
}

// bottomOfPile goes to the non-winner who finished furthest behind, provided
// they still held at least half of their starting stock.
func bottomOfPile(all []facts, f facts) awards.Claim {
	if f.winner || f.stockLeft*2 < f.stockSize {
		return awards.Claim{Value: f.stockLeft}
	}
	top := 0
	for _, o := range all {
		if !o.winner {
			top = max(top, o.stockLeft)
		}
	}
	if top == 0 {
		return awards.Claim{Value: f.stockLeft}
	}
	return awards.Claim{Strength: float64(f.stockLeft) / float64(top), Value: f.stockLeft}
}

// fallback is a participation title with a tiny claim, so every player can
// always be given a distinct award, however close the game was.
func fallback(_ []facts, f facts) awards.Claim {
	return awards.Claim{Strength: awards.FallbackStrength, Value: f.CardsPlayed}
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

	claims := make([][]awards.Claim, len(all)) // claims[seat][award]
	for i, f := range all {
		claims[i] = make([]awards.Claim, len(catalogue))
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
	pick := awards.Assign(claims, order)
	awardList := make([]Award, len(all))
	for i, j := range pick {
		a := Award{ID: catalogue[j].id, Value: claims[i][j].Value}
		if a.ID == AwardStuck {
			card := all[i].stuckCard
			a.Card = &card
		}
		awardList[i] = a
	}
	return &Result{Stats: stats, Awards: awardList}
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
