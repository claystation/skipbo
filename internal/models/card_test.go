package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCard(t *testing.T) {
	card := Card{
		Value: 5,
	}

	assert.Equal(t, 5, card.Value)
}

func TestCardPile(t *testing.T) {
	pile := CardPile{}
	pile.GenerateCards(1, 5)
	assert.Len(t, pile.GetCards(), 5)

	assert.Equal(t, 1, pile.GetCards()[0].Value)
}

func TestTakeCardFromPile(t *testing.T) {
	pile := CardPile{}
	pile.GenerateCards(1, 5)
	card := pile.TakeCard()
	assert.Len(t, pile.GetCards(), 4)
	assert.Equal(t, 1, card.Value)
}

func TestNewDeck(t *testing.T) {
	deck := NewDeck()

	// Test size of deck
	assert.Len(t, deck.Cards.GetCards(), 162)

	// Test Skipbo cards
	deckCounter := map[int]int{}
	for _, card := range deck.Cards.GetCards() {
		deckCounter[card.Value]++
	}
	assert.Equal(t, 18, deckCounter[0])

	// Test regular cards
	for i := 1; i <= 12; i++ {
		assert.Equal(t, deckCounter[i], 12)
	}
}

func TestShuffleDeck(t *testing.T) {
	deck := NewDeck()
	deckShuffled := NewDeck()

	// Test that the deck is shuffled
	assert.NotEqual(t, deck.Cards.GetCards(), deckShuffled.Cards.GetCards())
}
