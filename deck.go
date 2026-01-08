package skipbo

import (
	"math/rand"
)

// CardValue represents the value of a card
type CardValue int

const (
	// SkipBo is a wild card that can be used as any number
	SkipBo CardValue = 0
	// Numbered cards from 1 to 12
	One   CardValue = 1
	Two   CardValue = 2
	Three CardValue = 3
	Four  CardValue = 4
	Five  CardValue = 5
	Six   CardValue = 6
	Seven CardValue = 7
	Eight CardValue = 8
	Nine  CardValue = 9
	Ten   CardValue = 10
	Eleven CardValue = 11
	Twelve CardValue = 12
)

// Card represents a single card in the Skip-Bo deck
type Card struct {
	Value CardValue
}

// IsSkipBo returns true if the card is a Skip-Bo wild card
func (c Card) IsSkipBo() bool {
	return c.Value == SkipBo
}

// Deck represents a deck of Skip-Bo cards
type Deck struct {
	Cards []Card
}

// NewDeck creates a new Skip-Bo deck with 162 cards
// 144 numbered cards (12 of each number from 1-12) + 18 SKIP-BO cards
func NewDeck() *Deck {
	cards := make([]Card, 0, 162)
	
	// Add 12 cards of each number from 1 to 12 (144 total)
	for value := One; value <= Twelve; value++ {
		for i := 0; i < 12; i++ {
			cards = append(cards, Card{Value: value})
		}
	}
	
	// Add 18 SKIP-BO wild cards
	for i := 0; i < 18; i++ {
		cards = append(cards, Card{Value: SkipBo})
	}
	
	return &Deck{Cards: cards}
}

// Shuffle randomly shuffles the deck
func (d *Deck) Shuffle() {
	rand.Shuffle(len(d.Cards), func(i, j int) {
		d.Cards[i], d.Cards[j] = d.Cards[j], d.Cards[i]
	})
}

// Draw removes and returns the top card from the deck
// Returns nil if the deck is empty
func (d *Deck) Draw() *Card {
	if len(d.Cards) == 0 {
		return nil
	}
	
	card := d.Cards[0]
	d.Cards = d.Cards[1:]
	return &card
}

// DrawN draws n cards from the deck
// Returns the cards that were successfully drawn
func (d *Deck) DrawN(n int) []Card {
	if n > len(d.Cards) {
		n = len(d.Cards)
	}
	
	cards := make([]Card, 0, n)
	for i := 0; i < n; i++ {
		card := d.Draw()
		if card == nil {
			break
		}
		cards = append(cards, *card)
	}
	
	return cards
}

// RemainingCards returns the number of cards left in the deck
func (d *Deck) RemainingCards() int {
	return len(d.Cards)
}
