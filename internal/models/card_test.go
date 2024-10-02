package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewDeck(t *testing.T) {
	deck := NewDeck()

	// Test size of deck
	assert.Len(t, deck.Cards, 13)

	// Test Skipbo cards
	assert.Len(t, deck.Cards[0], 18)

	// Test regular cards
	for i := 1; i <= 12; i++ {
		assert.Len(t, deck.Cards[i], 12)
	}

	cardCount := 0
	for _, cards := range deck.Cards {
		cardCount += len(cards)
	}
	assert.Equal(t, 162, cardCount)
}
