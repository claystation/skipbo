package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewGame(t *testing.T) {
	players := []*Player{
		NewPlayer("player1"),
		NewPlayer("player2"),
	}
	game := NewGame(players)

	// Test players
	assert.Equal(t, players, game.Players)

	// Test deck
	assert.Len(t, game.Deck.Cards.GetCards(), 162)

	// Test score pile
	assert.Len(t, game.ScorePile, 4)
	assert.Len(t, game.ScorePile[0].GetCards(), 0)

	// Test turn
	assert.Equal(t, 0, game.Turn)

	// Test started
	assert.False(t, game.Started)
}

func TestDistributeCards(t *testing.T) {
	players := []*Player{
		NewPlayer("player1"),
		NewPlayer("player2"),
	}
	game := NewGame(players)

	// Test that cards are distributed
	game.Start()
	for _, player := range game.Players {
		assert.Len(t, player.StockPile, 20)
		assert.Len(t, player.Hand, 5)
		assert.Len(t, player.DiscardPiles, 4)
	}
	assert.True(t, game.Started)

	// Test that cards are not distributed again
	game.Start()
	for _, player := range game.Players {
		assert.Len(t, player.StockPile, 20)
	}
	game.End(players[0])
	game.Start()
	for _, player := range game.Players {
		assert.Len(t, player.StockPile, 20)
	}
}

func TestEndGame(t *testing.T) {
	players := []*Player{
		NewPlayer("player1"),
		NewPlayer("player2"),
	}
	game := NewGame(players)

	// Test that game can be ended
	game.Start()
	game.End(players[0])
	assert.False(t, game.Started)
	assert.Equal(t, players[0], game.Winner)

	// Test that game cannot be ended again
	game.End(players[1])
	assert.False(t, game.Started)
	assert.Equal(t, players[0], game.Winner)
}
