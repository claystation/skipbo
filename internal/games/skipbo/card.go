// Package skipbo is the pure Skip-Bo rules engine: no I/O, deterministic given a seed.
package skipbo

import "math/rand"

// Card is a Skip-Bo card: 1-12, or Wild (0). It is an int, not a byte, so that
// []Card marshals as a JSON array of numbers rather than base64.
type Card int

const (
	// Wild is the Skip-Bo card; it takes whatever number a build pile needs next.
	Wild Card = 0
	// MaxValue is the highest numbered card, which completes a build pile.
	MaxValue = 12

	copiesPerNumber = 12
	wildCount       = 18
	// DeckSize is the number of cards in a full deck.
	DeckSize = MaxValue*copiesPerNumber + wildCount
)

// Valid reports whether c is a Wild or a number in 1..MaxValue.
func (c Card) Valid() bool { return c >= Wild && c <= MaxValue }

// NewDeck returns an unshuffled 162-card deck.
func NewDeck() []Card {
	deck := make([]Card, 0, DeckSize)
	for v := Card(1); v <= MaxValue; v++ {
		for range copiesPerNumber {
			deck = append(deck, v)
		}
	}
	for range wildCount {
		deck = append(deck, Wild)
	}
	return deck
}

func shuffle(rng *rand.Rand, cards []Card) {
	rng.Shuffle(len(cards), func(i, j int) { cards[i], cards[j] = cards[j], cards[i] })
}
