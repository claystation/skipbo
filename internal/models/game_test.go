package models_test

import (
	"testing"

	"github.com/claystation/skipbo/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestNewGame(t *testing.T) {
	game := models.NewGame([]*models.Player{
		&models.Player{},
		&models.Player{},
	})
	assert.Len(t, game.Players[0].Hand.Cards, 5)
	assert.Len(t, game.Players[1].Hand.Cards, 5)
	assert.Len(t, game.Deck.Cards, 152)
	assert.Len(t, game.ScorePiles, 4)
	assert.Equal(t, 0, game.Turn)
}
