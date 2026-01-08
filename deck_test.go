package skipbo

import (
	"testing"
)

func TestNewDeck(t *testing.T) {
	deck := NewDeck()
	
	// Test total card count
	if len(deck.Cards) != 162 {
		t.Errorf("Expected 162 cards, got %d", len(deck.Cards))
	}
	
	// Count each card type
	cardCounts := make(map[CardValue]int)
	for _, card := range deck.Cards {
		cardCounts[card.Value]++
	}
	
	// Test Skip-Bo cards
	if cardCounts[SkipBo] != 18 {
		t.Errorf("Expected 18 Skip-Bo cards, got %d", cardCounts[SkipBo])
	}
	
	// Test numbered cards (1-12, 12 of each)
	for value := One; value <= Twelve; value++ {
		if cardCounts[value] != 12 {
			t.Errorf("Expected 12 cards of value %d, got %d", value, cardCounts[value])
		}
	}
}

func TestCardIsSkipBo(t *testing.T) {
	skipBoCard := Card{Value: SkipBo}
	if !skipBoCard.IsSkipBo() {
		t.Error("Skip-Bo card should return true for IsSkipBo()")
	}
	
	numberedCard := Card{Value: Five}
	if numberedCard.IsSkipBo() {
		t.Error("Numbered card should return false for IsSkipBo()")
	}
}

func TestDeckShuffle(t *testing.T) {
	deck1 := NewDeck()
	deck2 := NewDeck()
	
	deck1.Shuffle()
	
	// Check that cards are in a different order after shuffle
	// This test might occasionally fail due to randomness, but very unlikely
	different := false
	for i := 0; i < len(deck1.Cards) && i < 20; i++ {
		if deck1.Cards[i].Value != deck2.Cards[i].Value {
			different = true
			break
		}
	}
	
	if !different {
		t.Log("Warning: Shuffled deck appears to be in the same order (might happen rarely)")
	}
}

func TestDeckDraw(t *testing.T) {
	deck := NewDeck()
	initialCount := len(deck.Cards)
	
	card := deck.Draw()
	if card == nil {
		t.Error("Expected to draw a card, got nil")
	}
	
	if len(deck.Cards) != initialCount-1 {
		t.Errorf("Expected %d cards remaining, got %d", initialCount-1, len(deck.Cards))
	}
}

func TestDeckDrawEmpty(t *testing.T) {
	deck := &Deck{Cards: []Card{}}
	
	card := deck.Draw()
	if card != nil {
		t.Error("Expected nil when drawing from empty deck")
	}
}

func TestDeckDrawN(t *testing.T) {
	deck := NewDeck()
	initialCount := len(deck.Cards)
	
	cards := deck.DrawN(10)
	
	if len(cards) != 10 {
		t.Errorf("Expected to draw 10 cards, got %d", len(cards))
	}
	
	if len(deck.Cards) != initialCount-10 {
		t.Errorf("Expected %d cards remaining, got %d", initialCount-10, len(deck.Cards))
	}
}

func TestDeckDrawNMoreThanAvailable(t *testing.T) {
	deck := &Deck{Cards: []Card{
		{Value: One},
		{Value: Two},
		{Value: Three},
	}}
	
	cards := deck.DrawN(10)
	
	// Should only draw the 3 available cards
	if len(cards) != 3 {
		t.Errorf("Expected to draw 3 cards (all available), got %d", len(cards))
	}
	
	if len(deck.Cards) != 0 {
		t.Errorf("Expected 0 cards remaining, got %d", len(deck.Cards))
	}
}

func TestDeckRemainingCards(t *testing.T) {
	deck := NewDeck()
	
	if deck.RemainingCards() != 162 {
		t.Errorf("Expected 162 cards remaining, got %d", deck.RemainingCards())
	}
	
	deck.Draw()
	
	if deck.RemainingCards() != 161 {
		t.Errorf("Expected 161 cards remaining, got %d", deck.RemainingCards())
	}
}
