package skipbo

import (
	"fmt"
)

// Player represents a player in the game
type Player struct {
	ID            int
	Stockpile     []Card
	Hand          []Card
	DiscardPiles  [4][]Card
}

// GameBoard represents the complete game state
type GameBoard struct {
	Players      []*Player
	BuildPiles   [4][]Card
	DrawPile     *Deck
	DiscardPile  []Card
	NumPlayers   int
}

// NewGameBoard creates a new game board for the specified number of players
// Returns an error if the number of players is not between 2 and 6
func NewGameBoard(numPlayers int) (*GameBoard, error) {
	if numPlayers < 2 || numPlayers > 6 {
		return nil, fmt.Errorf("number of players must be between 2 and 6, got %d", numPlayers)
	}
	
	// Create and shuffle the deck
	deck := NewDeck()
	deck.Shuffle()
	
	// Determine stockpile size based on number of players
	stockpileSize := 30
	if numPlayers >= 5 {
		stockpileSize = 20
	}
	
	// Create players
	players := make([]*Player, numPlayers)
	for i := 0; i < numPlayers; i++ {
		players[i] = &Player{
			ID:           i + 1,
			Stockpile:    make([]Card, 0, stockpileSize),
			Hand:         make([]Card, 0, 5),
			DiscardPiles: [4][]Card{},
		}
		
		// Deal stockpile to each player
		players[i].Stockpile = deck.DrawN(stockpileSize)
		
		// Deal initial hand of 5 cards to each player
		players[i].Hand = deck.DrawN(5)
	}
	
	// Create the game board
	gameBoard := &GameBoard{
		Players:     players,
		BuildPiles:  [4][]Card{},
		DrawPile:    deck,
		DiscardPile: make([]Card, 0),
		NumPlayers:  numPlayers,
	}
	
	return gameBoard, nil
}

// GetPlayer returns the player with the specified ID
func (gb *GameBoard) GetPlayer(playerID int) (*Player, error) {
	if playerID < 1 || playerID > gb.NumPlayers {
		return nil, fmt.Errorf("invalid player ID: %d", playerID)
	}
	return gb.Players[playerID-1], nil
}

// RefillHand refills a player's hand to 5 cards from the draw pile
func (gb *GameBoard) RefillHand(playerID int) error {
	player, err := gb.GetPlayer(playerID)
	if err != nil {
		return err
	}
	
	cardsNeeded := 5 - len(player.Hand)
	if cardsNeeded > 0 {
		newCards := gb.DrawPile.DrawN(cardsNeeded)
		player.Hand = append(player.Hand, newCards...)
	}
	
	return nil
}

// GetBuildPileTop returns the top card value of the specified build pile
// Returns 0 if the pile is empty
func (gb *GameBoard) GetBuildPileTop(pileIndex int) CardValue {
	if pileIndex < 0 || pileIndex >= 4 {
		return 0
	}
	
	pile := gb.BuildPiles[pileIndex]
	if len(pile) == 0 {
		return 0
	}
	
	return pile[len(pile)-1].Value
}

// CanPlayOnBuildPile checks if a card can be played on the specified build pile
func (gb *GameBoard) CanPlayOnBuildPile(card Card, pileIndex int) bool {
	if pileIndex < 0 || pileIndex >= 4 {
		return false
	}
	
	pile := gb.BuildPiles[pileIndex]
	
	// Empty pile can only accept 1 or Skip-Bo
	if len(pile) == 0 {
		return card.Value == One || card.IsSkipBo()
	}
	
	topValue := pile[len(pile)-1].Value
	
	// Skip-Bo can be played as any number
	if card.IsSkipBo() {
		return topValue < Twelve
	}
	
	// Card must be exactly one more than the top card
	return card.Value == topValue+1
}

// PlayCardOnBuildPile adds a card to the specified build pile
func (gb *GameBoard) PlayCardOnBuildPile(card Card, pileIndex int) error {
	if !gb.CanPlayOnBuildPile(card, pileIndex) {
		return fmt.Errorf("cannot play card %d on build pile %d", card.Value, pileIndex)
	}
	
	gb.BuildPiles[pileIndex] = append(gb.BuildPiles[pileIndex], card)
	
	// If the pile reaches 12, move it to discard and clear the build pile
	if len(gb.BuildPiles[pileIndex]) == 12 {
		gb.DiscardPile = append(gb.DiscardPile, gb.BuildPiles[pileIndex]...)
		gb.BuildPiles[pileIndex] = []Card{}
	}
	
	return nil
}

// PlayFromHand plays a card from a player's hand to a build pile
func (gb *GameBoard) PlayFromHand(playerID int, handIndex int, buildPileIndex int) error {
	player, err := gb.GetPlayer(playerID)
	if err != nil {
		return err
	}
	
	if handIndex < 0 || handIndex >= len(player.Hand) {
		return fmt.Errorf("invalid hand index: %d", handIndex)
	}
	
	card := player.Hand[handIndex]
	
	if err := gb.PlayCardOnBuildPile(card, buildPileIndex); err != nil {
		return err
	}
	
	// Remove the card from hand
	player.Hand = append(player.Hand[:handIndex], player.Hand[handIndex+1:]...)
	
	// Auto-refill hand if it becomes empty
	if len(player.Hand) == 0 {
		if err := gb.RefillHand(playerID); err != nil {
			return err
		}
	}
	
	return nil
}

// PlayFromStockpile plays the top card from a player's stockpile to a build pile
func (gb *GameBoard) PlayFromStockpile(playerID int, buildPileIndex int) error {
	player, err := gb.GetPlayer(playerID)
	if err != nil {
		return err
	}
	
	if len(player.Stockpile) == 0 {
		return fmt.Errorf("stockpile is empty")
	}
	
	// Top of stockpile is the last card
	card := player.Stockpile[len(player.Stockpile)-1]
	
	if err := gb.PlayCardOnBuildPile(card, buildPileIndex); err != nil {
		return err
	}
	
	// Remove the top card from stockpile
	player.Stockpile = player.Stockpile[:len(player.Stockpile)-1]
	
	return nil
}

// PlayFromDiscardPile plays the top card from a player's discard pile to a build pile
func (gb *GameBoard) PlayFromDiscardPile(playerID int, discardPileIndex int, buildPileIndex int) error {
	player, err := gb.GetPlayer(playerID)
	if err != nil {
		return err
	}
	
	if discardPileIndex < 0 || discardPileIndex >= 4 {
		return fmt.Errorf("invalid discard pile index: %d", discardPileIndex)
	}
	
	discardPile := player.DiscardPiles[discardPileIndex]
	if len(discardPile) == 0 {
		return fmt.Errorf("discard pile %d is empty", discardPileIndex)
	}
	
	// Top of discard pile is the last card
	card := discardPile[len(discardPile)-1]
	
	if err := gb.PlayCardOnBuildPile(card, buildPileIndex); err != nil {
		return err
	}
	
	// Remove the top card from discard pile
	player.DiscardPiles[discardPileIndex] = discardPile[:len(discardPile)-1]
	
	return nil
}

// DiscardFromHand discards a card from a player's hand to one of their discard piles
func (gb *GameBoard) DiscardFromHand(playerID int, handIndex int, discardPileIndex int) error {
	player, err := gb.GetPlayer(playerID)
	if err != nil {
		return err
	}
	
	if handIndex < 0 || handIndex >= len(player.Hand) {
		return fmt.Errorf("invalid hand index: %d", handIndex)
	}
	
	if discardPileIndex < 0 || discardPileIndex >= 4 {
		return fmt.Errorf("invalid discard pile index: %d", discardPileIndex)
	}
	
	card := player.Hand[handIndex]
	
	// Add card to the discard pile
	player.DiscardPiles[discardPileIndex] = append(player.DiscardPiles[discardPileIndex], card)
	
	// Remove card from hand
	player.Hand = append(player.Hand[:handIndex], player.Hand[handIndex+1:]...)
	
	// Refill hand to 5 cards
	return gb.RefillHand(playerID)
}

// GetPlayerView returns a view of the game state visible to a specific player
// The player can see their own hand but not other players' hands
func (gb *GameBoard) GetPlayerView(playerID int) (map[string]interface{}, error) {
	if playerID < 1 || playerID > gb.NumPlayers {
		return nil, fmt.Errorf("invalid player ID: %d", playerID)
	}
	
	// Build player-specific information
	players := make([]map[string]interface{}, len(gb.Players))
	for i, p := range gb.Players {
		playerInfo := map[string]interface{}{
			"id":                p.ID,
			"stockpileCount":    len(p.Stockpile),
			"handCount":         len(p.Hand),
			"discardPileCounts": gb.getDiscardPileCounts(p.DiscardPiles),
		}
		
		// Add stockpile top if available
		if len(p.Stockpile) > 0 {
			playerInfo["stockpileTop"] = p.Stockpile[len(p.Stockpile)-1].Value
		} else {
			playerInfo["stockpileTop"] = nil
		}
		
		// Add discard pile tops
		discardTops := make([]interface{}, 4)
		for j, pile := range p.DiscardPiles {
			if len(pile) > 0 {
				discardTops[j] = pile[len(pile)-1].Value
			} else {
				discardTops[j] = nil
			}
		}
		playerInfo["discardPileTops"] = discardTops
		
		// Only show hand cards for the current player
		if p.ID == playerID {
			handCards := make([]int, len(p.Hand))
			for k, card := range p.Hand {
				handCards[k] = int(card.Value)
			}
			playerInfo["hand"] = handCards
		}
		
		players[i] = playerInfo
	}
	
	// Build pile information
	buildPileTops := make([]interface{}, 4)
	for i, pile := range gb.BuildPiles {
		if len(pile) > 0 {
			buildPileTops[i] = pile[len(pile)-1].Value
		} else {
			buildPileTops[i] = nil
		}
	}
	
	return map[string]interface{}{
		"playerID":      playerID,
		"players":       players,
		"buildPiles":    buildPileTops,
		"drawPileCount": gb.DrawPile.RemainingCards(),
	}, nil
}

func (gb *GameBoard) getDiscardPileCounts(piles [4][]Card) []int {
	counts := make([]int, 4)
	for i, pile := range piles {
		counts[i] = len(pile)
	}
	return counts
}
