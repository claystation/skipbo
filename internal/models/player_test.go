package models_test

import (
	"testing"

	"github.com/claystation/skipbo/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestNewPlayer(t *testing.T) {
	player := models.NewPlayer("Clay")
	assert.Equal(t, "Clay", player.Name)
	assert.Len(t, player.Hand.Cards, 0)
}
