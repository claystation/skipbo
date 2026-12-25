package skipbo

import "fmt"

// allPiles lists every card location in the game, so conservation checks
// cannot silently miss a pile.
func (g *Game) allPiles() [][]Card {
	piles := [][]Card{g.Draw, g.Recycle}
	piles = append(piles, g.Build...)
	for _, p := range g.Players {
		piles = append(piles, p.Stock, p.Hand)
		piles = append(piles, p.Discard...)
	}
	return piles
}

// Validate checks the card-conservation invariant: the cards in play are
// exactly one full deck (none created, lost or duplicated), and the pass
// streak is below a full round (a full round is broken into a recycle).
func (g *Game) Validate() error {
	if g.passes < 0 || g.passes >= len(g.Players) {
		return fmt.Errorf("pass streak %d out of range", g.passes)
	}
	var want, got [MaxValue + 1]int
	for v := range want {
		want[v] = copiesPerNumber
	}
	want[Wild] = wildCount
	total := 0
	for _, pile := range g.allPiles() {
		for _, c := range pile {
			if !c.Valid() {
				return fmt.Errorf("invalid card %d", c)
			}
			got[c]++
		}
		total += len(pile)
	}
	if got != want {
		return fmt.Errorf("card counts %v (total %d), want %v (total %d)", got, total, want, DeckSize)
	}
	return nil
}
