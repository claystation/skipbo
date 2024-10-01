package engine

import (
	"github.com/claystation/skipbo/internal/models"
)

func StartNewGame(players []*models.Player) *models.Game {
	game := &models.Game{
		Players: players,
		Deck:    *models.NewDeck(),
	}
	return game
}
