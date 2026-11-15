package game

import "fmt"

// Validate checks the card-conservation invariant: every card of the deck is
// in exactly one place (no card created, lost or duplicated) and all cards are valid.
func (g *Game) Validate() error {
	var counts [MaxValue + 1]int
	add := func(cards []Card) error {
		for _, c := range cards {
			if !c.Valid() {
				return fmt.Errorf("invalid card %d", c)
			}
			counts[c]++
		}
		return nil
	}
	piles := [][]Card{g.Draw, g.Recycle}
	piles = append(piles, g.Build...)
	for _, p := range g.Players {
		piles = append(piles, p.Stock, p.Hand)
		piles = append(piles, p.Discard...)
	}
	total := 0
	for _, pile := range piles {
		if err := add(pile); err != nil {
			return err
		}
		total += len(pile)
	}
	if total != DeckSize {
		return fmt.Errorf("card count = %d, want %d", total, DeckSize)
	}
	for v, n := range counts {
		want := copiesPerNumber
		if Card(v) == Wild {
			want = wildCount
		}
		if n != want {
			return fmt.Errorf("card %d appears %d times, want %d", v, n, want)
		}
	}
	return nil
}
