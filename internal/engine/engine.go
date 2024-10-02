package engine

import (
	"fmt"

	"github.com/claystation/skipbo/internal/models"
)

func StartNewGame(playerAmount int) models.Game {
	game := models.Game{
		Players: make([]models.Player, playerAmount),
		Deck:    *models.NewDeck(),
	}
	for i := 0; i < playerAmount; i++ {
		game.Players[i] = *models.NewPlayer(fmt.Sprintf("Player %d", i+1))
	}
	return game
}
