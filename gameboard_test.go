package skipbo

import (
	"fmt"
	"testing"
)

func TestNewGameBoardValidPlayers(t *testing.T) {
	tests := []struct {
		numPlayers       int
		expectedStockpile int
	}{
		{2, 30},
		{3, 30},
		{4, 30},
		{5, 20},
		{6, 20},
	}
	
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%d_players", tt.numPlayers), func(t *testing.T) {
			gb, err := NewGameBoard(tt.numPlayers)
			if err != nil {
				t.Fatalf("Expected no error, got %v", err)
			}
			
			if gb.NumPlayers != tt.numPlayers {
				t.Errorf("Expected %d players, got %d", tt.numPlayers, gb.NumPlayers)
			}
			
			if len(gb.Players) != tt.numPlayers {
				t.Errorf("Expected %d players in array, got %d", tt.numPlayers, len(gb.Players))
			}
			
			// Check each player has correct stockpile and hand size
			for i, player := range gb.Players {
				if player.ID != i+1 {
					t.Errorf("Expected player ID %d, got %d", i+1, player.ID)
				}
				
				if len(player.Stockpile) != tt.expectedStockpile {
					t.Errorf("Expected stockpile of %d cards, got %d", tt.expectedStockpile, len(player.Stockpile))
				}
				
				if len(player.Hand) != 5 {
					t.Errorf("Expected hand of 5 cards, got %d", len(player.Hand))
				}
				
				// Check discard piles are initialized
				if len(player.DiscardPiles) != 4 {
					t.Errorf("Expected 4 discard piles, got %d", len(player.DiscardPiles))
				}
			}
			
			// Check build piles are initialized
			if len(gb.BuildPiles) != 4 {
				t.Errorf("Expected 4 build piles, got %d", len(gb.BuildPiles))
			}
			
			// Check that cards were drawn from the deck
			totalCardsDealt := tt.numPlayers * (tt.expectedStockpile + 5)
			expectedRemaining := 162 - totalCardsDealt
			if gb.DrawPile.RemainingCards() != expectedRemaining {
				t.Errorf("Expected %d cards remaining in draw pile, got %d", expectedRemaining, gb.DrawPile.RemainingCards())
			}
		})
	}
}

func TestNewGameBoardInvalidPlayers(t *testing.T) {
	tests := []int{0, 1, 7, 10, -1}
	
	for _, numPlayers := range tests {
		t.Run(fmt.Sprintf("%d_players", numPlayers), func(t *testing.T) {
			gb, err := NewGameBoard(numPlayers)
			if err == nil {
				t.Errorf("Expected error for %d players, got nil", numPlayers)
			}
			if gb != nil {
				t.Error("Expected nil game board for invalid player count")
			}
		})
	}
}

func TestGetPlayer(t *testing.T) {
	gb, err := NewGameBoard(3)
	if err != nil {
		t.Fatalf("Failed to create game board: %v", err)
	}
	
	// Test valid player IDs
	for i := 1; i <= 3; i++ {
		player, err := gb.GetPlayer(i)
		if err != nil {
			t.Errorf("Expected no error for player %d, got %v", i, err)
		}
		if player == nil {
			t.Errorf("Expected player %d, got nil", i)
			continue
		}
		if player.ID != i {
			t.Errorf("Expected player ID %d, got %d", i, player.ID)
		}
	}
	
	// Test invalid player IDs
	invalidIDs := []int{0, 4, -1, 10}
	for _, id := range invalidIDs {
		player, err := gb.GetPlayer(id)
		if err == nil {
			t.Errorf("Expected error for invalid player ID %d", id)
		}
		if player != nil {
			t.Error("Expected nil player for invalid ID")
		}
	}
}

func TestRefillHand(t *testing.T) {
	gb, err := NewGameBoard(2)
	if err != nil {
		t.Fatalf("Failed to create game board: %v", err)
	}
	
	player := gb.Players[0]
	
	// Remove some cards from hand
	player.Hand = player.Hand[:2]
	
	err = gb.RefillHand(1)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	if len(player.Hand) != 5 {
		t.Errorf("Expected hand to be refilled to 5 cards, got %d", len(player.Hand))
	}
}

func TestGetBuildPileTop(t *testing.T) {
	gb, _ := NewGameBoard(2)
	
	// Test empty pile
	topValue := gb.GetBuildPileTop(0)
	if topValue != 0 {
		t.Errorf("Expected 0 for empty pile, got %d", topValue)
	}
	
	// Add a card to the pile
	gb.BuildPiles[0] = []Card{{Value: Five}}
	
	topValue = gb.GetBuildPileTop(0)
	if topValue != Five {
		t.Errorf("Expected %d for pile top, got %d", Five, topValue)
	}
	
	// Test invalid pile index
	topValue = gb.GetBuildPileTop(-1)
	if topValue != 0 {
		t.Errorf("Expected 0 for invalid index, got %d", topValue)
	}
	
	topValue = gb.GetBuildPileTop(4)
	if topValue != 0 {
		t.Errorf("Expected 0 for invalid index, got %d", topValue)
	}
}

func TestCanPlayOnBuildPile(t *testing.T) {
	gb, _ := NewGameBoard(2)
	
	tests := []struct {
		name      string
		pile      []Card
		card      Card
		pileIndex int
		expected  bool
	}{
		{"Empty pile accepts 1", []Card{}, Card{Value: One}, 0, true},
		{"Empty pile accepts Skip-Bo", []Card{}, Card{Value: SkipBo}, 0, true},
		{"Empty pile rejects 2", []Card{}, Card{Value: Two}, 0, false},
		{"Pile with 1 accepts 2", []Card{{Value: One}}, Card{Value: Two}, 0, true},
		{"Pile with 1 accepts Skip-Bo", []Card{{Value: One}}, Card{Value: SkipBo}, 0, true},
		{"Pile with 1 rejects 3", []Card{{Value: One}}, Card{Value: Three}, 0, false},
		{"Pile with 5 accepts 6", []Card{{Value: Five}}, Card{Value: Six}, 0, true},
		{"Pile with 11 accepts 12", []Card{{Value: Eleven}}, Card{Value: Twelve}, 0, true},
		{"Pile with 12 rejects Skip-Bo", []Card{{Value: Twelve}}, Card{Value: SkipBo}, 0, false},
		{"Invalid pile index", []Card{}, Card{Value: One}, -1, false},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gb.BuildPiles[0] = tt.pile
			result := gb.CanPlayOnBuildPile(tt.card, tt.pileIndex)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestPlayCardOnBuildPile(t *testing.T) {
	gb, _ := NewGameBoard(2)
	
	// Test playing valid card on empty pile
	err := gb.PlayCardOnBuildPile(Card{Value: One}, 0)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	if len(gb.BuildPiles[0]) != 1 {
		t.Errorf("Expected 1 card in pile, got %d", len(gb.BuildPiles[0]))
	}
	
	// Test playing sequential card
	err = gb.PlayCardOnBuildPile(Card{Value: Two}, 0)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	if len(gb.BuildPiles[0]) != 2 {
		t.Errorf("Expected 2 cards in pile, got %d", len(gb.BuildPiles[0]))
	}
	
	// Test playing invalid card
	err = gb.PlayCardOnBuildPile(Card{Value: Five}, 0)
	if err == nil {
		t.Error("Expected error for invalid card play")
	}
}

func TestPlayCardOnBuildPileComplete(t *testing.T) {
	gb, _ := NewGameBoard(2)
	
	// Build a pile up to 11
	for i := One; i < Twelve; i++ {
		gb.BuildPiles[0] = append(gb.BuildPiles[0], Card{Value: i})
	}
	
	initialDiscardSize := len(gb.DiscardPile)
	
	// Play the 12th card to complete the pile
	err := gb.PlayCardOnBuildPile(Card{Value: Twelve}, 0)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	// Build pile should be cleared
	if len(gb.BuildPiles[0]) != 0 {
		t.Errorf("Expected build pile to be cleared, got %d cards", len(gb.BuildPiles[0]))
	}
	
	// Discard pile should have the 12 cards
	if len(gb.DiscardPile) != initialDiscardSize+12 {
		t.Errorf("Expected discard pile to have %d cards, got %d", initialDiscardSize+12, len(gb.DiscardPile))
	}
}

func TestPlayFromHand(t *testing.T) {
	gb, _ := NewGameBoard(2)
	player := gb.Players[0]
	
	// Save initial hand card
	cardToPlay := player.Hand[0]
	
	// Set up build pile to accept the card
	if cardToPlay.Value != One && !cardToPlay.IsSkipBo() {
		gb.BuildPiles[0] = []Card{{Value: cardToPlay.Value - 1}}
	}
	
	err := gb.PlayFromHand(1, 0, 0)
	if err != nil && cardToPlay.Value != One && !cardToPlay.IsSkipBo() {
		t.Errorf("Expected no error, got %v", err)
	}
	
	// Test playing from invalid hand index
	err = gb.PlayFromHand(1, 10, 0)
	if err == nil {
		t.Error("Expected error for invalid hand index")
	}
	
	// Test with invalid player ID
	err = gb.PlayFromHand(99, 0, 0)
	if err == nil {
		t.Error("Expected error for invalid player ID")
	}
}

func TestPlayFromHandAutoRefill(t *testing.T) {
	gb, _ := NewGameBoard(2)
	player := gb.Players[0]
	
	// Empty the hand
	player.Hand = []Card{{Value: One}}
	
	// Play the only card
	err := gb.PlayFromHand(1, 0, 0)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	// Hand should be refilled to 5 cards (if draw pile has enough)
	if len(player.Hand) == 0 && gb.DrawPile.RemainingCards() > 0 {
		t.Error("Expected hand to be refilled after playing all cards")
	}
}

func TestPlayFromStockpile(t *testing.T) {
	gb, _ := NewGameBoard(2)
	player := gb.Players[0]
	
	initialStockpileSize := len(player.Stockpile)
	stockpileTop := player.Stockpile[len(player.Stockpile)-1]
	
	// Set up build pile to accept the card
	if stockpileTop.Value != One && !stockpileTop.IsSkipBo() {
		gb.BuildPiles[0] = []Card{{Value: stockpileTop.Value - 1}}
	}
	
	err := gb.PlayFromStockpile(1, 0)
	if err != nil && stockpileTop.Value != One && !stockpileTop.IsSkipBo() {
		t.Errorf("Expected no error, got %v", err)
	}
	
	if stockpileTop.Value == One || stockpileTop.IsSkipBo() {
		// Stockpile should have one less card
		if len(player.Stockpile) != initialStockpileSize-1 {
			t.Errorf("Expected stockpile to have %d cards, got %d", initialStockpileSize-1, len(player.Stockpile))
		}
	}
	
	// Test with empty stockpile
	player.Stockpile = []Card{}
	err = gb.PlayFromStockpile(1, 0)
	if err == nil {
		t.Error("Expected error for empty stockpile")
	}
	
	// Test with invalid player ID
	err = gb.PlayFromStockpile(99, 0)
	if err == nil {
		t.Error("Expected error for invalid player ID")
	}
}

func TestPlayFromDiscardPile(t *testing.T) {
	gb, _ := NewGameBoard(2)
	player := gb.Players[0]
	
	// Add a card to a discard pile
	player.DiscardPiles[0] = []Card{{Value: One}}
	
	err := gb.PlayFromDiscardPile(1, 0, 0)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	// Discard pile should be empty
	if len(player.DiscardPiles[0]) != 0 {
		t.Errorf("Expected empty discard pile, got %d cards", len(player.DiscardPiles[0]))
	}
	
	// Test with empty discard pile
	err = gb.PlayFromDiscardPile(1, 1, 0)
	if err == nil {
		t.Error("Expected error for empty discard pile")
	}
	
	// Test with invalid discard pile index
	err = gb.PlayFromDiscardPile(1, 5, 0)
	if err == nil {
		t.Error("Expected error for invalid discard pile index")
	}
	
	// Test with invalid player ID
	err = gb.PlayFromDiscardPile(99, 0, 0)
	if err == nil {
		t.Error("Expected error for invalid player ID")
	}
}

func TestDiscardFromHand(t *testing.T) {
	gb, _ := NewGameBoard(2)
	player := gb.Players[0]
	
	initialHandSize := len(player.Hand)
	cardToDiscard := player.Hand[0]
	
	err := gb.DiscardFromHand(1, 0, 0)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	// Discard pile should have the card
	if len(player.DiscardPiles[0]) != 1 {
		t.Errorf("Expected 1 card in discard pile, got %d", len(player.DiscardPiles[0]))
	}
	
	if player.DiscardPiles[0][0].Value != cardToDiscard.Value {
		t.Errorf("Expected card %d in discard pile, got %d", cardToDiscard.Value, player.DiscardPiles[0][0].Value)
	}
	
	// Hand should be refilled to 5 cards
	if len(player.Hand) != initialHandSize && gb.DrawPile.RemainingCards() > 0 {
		t.Errorf("Expected hand to maintain %d cards, got %d", initialHandSize, len(player.Hand))
	}
	
	// Test with invalid hand index
	err = gb.DiscardFromHand(1, 10, 0)
	if err == nil {
		t.Error("Expected error for invalid hand index")
	}
	
	// Test with invalid discard pile index
	err = gb.DiscardFromHand(1, 0, 5)
	if err == nil {
		t.Error("Expected error for invalid discard pile index")
	}
	
	// Test with invalid player ID
	err = gb.DiscardFromHand(99, 0, 0)
	if err == nil {
		t.Error("Expected error for invalid player ID")
	}
}

func TestGetPlayerView(t *testing.T) {
	gb, _ := NewGameBoard(3)
	
	// Get view for player 1
	view, err := gb.GetPlayerView(1)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}
	
	if view == nil {
		t.Fatal("Expected non-nil view")
	}
	
	// Check that view contains expected fields
	if _, ok := view["playerID"]; !ok {
		t.Error("Expected playerID in view")
	}
	
	if _, ok := view["players"]; !ok {
		t.Error("Expected players in view")
	}
	
	if _, ok := view["buildPiles"]; !ok {
		t.Error("Expected buildPiles in view")
	}
	
	if _, ok := view["drawPileCount"]; !ok {
		t.Error("Expected drawPileCount in view")
	}
	
	// Verify that player 1 can see their own hand
	players := view["players"].([]map[string]interface{})
	player1Info := players[0]
	if _, ok := player1Info["hand"]; !ok {
		t.Error("Expected player 1 to see their own hand")
	}
	
	// Verify that player 1 cannot see other players' hands
	for i := 1; i < len(players); i++ {
		if _, ok := players[i]["hand"]; ok {
			t.Errorf("Expected player 1 not to see player %d's hand", i+1)
		}
	}
	
	// Test with invalid player ID
	_, err = gb.GetPlayerView(99)
	if err == nil {
		t.Error("Expected error for invalid player ID")
	}
}
