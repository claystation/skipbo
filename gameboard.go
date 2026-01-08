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
