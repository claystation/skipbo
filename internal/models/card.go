package models

type Card struct {
	Value int
}

type Deck struct {
	Cards [][]Card
}

func NewDeck() *Deck {
	deck := &Deck{
		Cards: make([][]Card, 13),
	}
	for i := 0; i < 18; i++ {
		deck.Cards[0] = append(deck.Cards[0], Card{Value: 0})
	}
	for i := 1; i <= 12; i++ {
		deck.Cards[i] = make([]Card, 0)
		for j := 0; j < 12; j++ {
			deck.Cards[i] = append(deck.Cards[i], Card{Value: i})
		}
	}
	return deck
}
