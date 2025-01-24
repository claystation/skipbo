package models_test

import (
	"testing"

	"github.com/claystation/skipbo/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestNew2PlayerGame(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("Player 1"),
		models.NewPlayer("Player 2"),
	})
	assert.Len(t, game.Players[0].Hand.Cards, 5)
	assert.Len(t, game.Players[1].Hand.Cards, 5)
	assert.Len(t, game.Players[0].StockPile.Cards, 30)
	assert.Len(t, game.Players[1].StockPile.Cards, 30)
	assert.Len(t, game.Deck.Cards, 92)
	assert.Len(t, game.ScorePiles, 4)
	assert.Equal(t, 0, game.Turn)
}

func TestNew5PlayerGame(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("Player 1"),
		models.NewPlayer("Player 2"),
		models.NewPlayer("Player 3"),
		models.NewPlayer("Player 4"),
		models.NewPlayer("Player 5"),
	})
	assert.Len(t, game.Players[0].Hand.Cards, 5)
	assert.Len(t, game.Players[4].Hand.Cards, 5)
	assert.Len(t, game.Players[0].StockPile.Cards, 20)
	assert.Len(t, game.Players[4].StockPile.Cards, 20)
	assert.Len(t, game.Deck.Cards, 37)
	assert.Len(t, game.ScorePiles, 4)
	assert.Equal(t, 0, game.Turn)
}

func TestValidPlayer(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	assert.Len(t, game.Players, 2)

	err := game.PlayFromHand(-1, 0, 0)
	assert.Error(t, err)

	err = game.PlayFromHand(2, 0, 0)
	assert.Error(t, err)

	err = game.PlayFromHand(0, 0, 0)
	assert.NotErrorIs(t, err, models.ErrInvalidPlayer)

}

func TestPlayingOnTurn(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	assert.Equal(t, 0, game.Turn)
	err := game.PlayFromHand(0, 3, 0)
	assert.NotErrorIs(t, err, models.ErrNotPlayersTurn)
	err = game.PlayFromHand(1, 3, 0)
	assert.ErrorIs(t, err, models.ErrNotPlayersTurn)
}

func TestPlayInvalidCardFromHand(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	err := game.PlayFromHand(0, -1, 0)
	assert.Error(t, err)

	err = game.PlayFromHand(0, 5, 0)
	assert.Error(t, err)

	err = game.PlayFromHand(0, 0, 1)
	assert.NotErrorIs(t, err, models.ErrInvalidCard)

	game.Players[0].Hand = &models.Pile{
		Cards: []int{},
	}

	err = game.PlayFromHand(0, 1, 0)
	assert.Error(t, err)
}

func TestInvalidScorePile(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	err := game.PlayFromHand(0, 0, -1)
	assert.Error(t, err)

	err = game.PlayFromHand(0, 0, 4)
	assert.Error(t, err)

	err = game.PlayFromHand(0, 0, 0)
	assert.NotErrorIs(t, err, models.ErrInvalidScorePile)
}

func TestPlayValidMove(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	game.Players[0].Hand = &models.Pile{
		Cards: []int{1, 2, 3, 4, 5},
	}
	lastCard := game.ScorePiles[0].GetLastCard()
	assert.Equal(t, 0, lastCard)

	err := game.PlayFromHand(0, 4, 0)
	assert.Error(t, err)
	assert.Len(t, game.Players[0].Hand.Cards, 5)
	assert.Len(t, game.ScorePiles[0].Cards, 0)

	err = game.PlayFromHand(0, 0, 0)
	assert.NoError(t, err)
	assert.Len(t, game.Players[0].Hand.Cards, 4)
	assert.Len(t, game.ScorePiles[0].Cards, 1)
}

func TestPlaySkipboMove(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	game.Players[0].Hand = &models.Pile{
		Cards: []int{0, 2, 3, 4, 5},
	}
	game.ScorePiles[1] = models.ScorePile{
		Pile: models.Pile{
			Cards: []int{1, 2, 3, 4},
		},
	}

	lastCard := game.ScorePiles[1].GetLastCard()
	assert.Equal(t, 4, lastCard)

	err := game.PlayFromHand(0, 2, 1)
	assert.Error(t, err)
	assert.Len(t, game.Players[0].Hand.Cards, 5)
	assert.Len(t, game.ScorePiles[1].Cards, 4)

	err = game.PlayFromHand(0, 0, 1)
	assert.NoError(t, err)
	assert.Len(t, game.Players[0].Hand.Cards, 4)
	assert.Len(t, game.ScorePiles[1].Cards, 5)

	lastCard = game.ScorePiles[1].GetLastCard()
	assert.Equal(t, 5, lastCard)
	assert.NoError(t, err)
}

func TestPlayInvalidMove(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	game.ScorePiles[0].AddCard(1)
	game.ScorePiles[1].AddPile(&models.Pile{
		Cards: []int{1, 2, 3, 4, 5},
	})

	game.Players[0].Hand = &models.Pile{
		Cards: []int{1, 2, 3, 4, 5},
	}
	lastCard := game.ScorePiles[0].GetLastCard()
	assert.Equal(t, 1, lastCard)

	err := game.PlayFromHand(0, 4, 0)
	assert.Error(t, err)
	assert.ErrorIs(t, err, models.ErrInvalidMove)
	assert.Len(t, game.Players[0].Hand.Cards, 5)
	assert.Len(t, game.ScorePiles[0].Cards, 1)
}

func TestDrawNewHandOnEmptyHand(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	game.Players[0].Hand = &models.Pile{
		Cards: []int{1, 2, 3, 4, 5},
	}

	err := game.PlayFromHand(0, 0, 0)
	assert.NoError(t, err)
	err = game.PlayFromHand(0, 0, 0)
	assert.NoError(t, err)
	err = game.PlayFromHand(0, 0, 0)
	assert.NoError(t, err)
	err = game.PlayFromHand(0, 0, 0)
	assert.NoError(t, err)
	err = game.PlayFromHand(0, 0, 0)
	assert.NoError(t, err)

	assert.Len(t, game.Players[0].Hand.Cards, 5)
}

func TestPlayFromDiscardPile(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	game.Players[0].DiscardPile[0] = models.Pile{
		Cards: []int{10, 9, 10},
	}
	game.Players[0].DiscardPile[1] = models.Pile{
		Cards: []int{2, 9, 1},
	}

	lastCard := game.ScorePiles[0].GetLastCard()
	assert.Equal(t, 0, lastCard)

	err := game.PlayFromDiscardPile(0, 0, 0)
	assert.Error(t, err)
	assert.Len(t, game.Players[0].DiscardPile[0].Cards, 3)
	assert.Len(t, game.ScorePiles[0].Cards, 0)

	err = game.PlayFromDiscardPile(0, 1, 0)
	assert.NoError(t, err)
	assert.Len(t, game.Players[0].DiscardPile[1].Cards, 2)
	assert.Len(t, game.ScorePiles[0].Cards, 1)
}

func TestPlaySkipboFromDiscardPile(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	game.Players[0].DiscardPile[0] = models.Pile{
		Cards: []int{9, 10, 0},
	}
	game.ScorePiles[1] = models.ScorePile{
		Pile: models.Pile{
			Cards: []int{1, 2, 3, 4},
		},
	}

	lastCard := game.ScorePiles[1].GetLastCard()
	assert.Equal(t, 4, lastCard)

	err := game.PlayFromDiscardPile(0, 0, 1)
	assert.NoError(t, err)
	assert.Len(t, game.Players[0].DiscardPile[0].Cards, 2)
	assert.Len(t, game.ScorePiles[1].Cards, 5)
	assert.Equal(t, 5, game.ScorePiles[1].GetLastCard())
}

func TestInvalidPlayFromDiscardPile(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	game.Players[0].DiscardPile[0] = models.Pile{
		Cards: []int{10, 9, 10},
	}
	game.Players[0].DiscardPile[1] = models.Pile{
		Cards: []int{2, 9, 1},
	}

	// Invalid player
	err := game.PlayFromDiscardPile(3, 0, 0)
	assert.Error(t, err)

	// Not players turn
	err = game.PlayFromDiscardPile(1, 0, 4)
	assert.Error(t, err)

	// Invalid discard pile
	err = game.PlayFromDiscardPile(0, 4, 0)
	assert.Error(t, err)

	// Invalid score pile
	err = game.PlayFromDiscardPile(0, 0, 4)
	assert.Error(t, err)

	// Discard pile empty
	err = game.PlayFromDiscardPile(0, 2, 0)
	assert.Error(t, err)

	// Invalid move
	err = game.PlayFromDiscardPile(0, 0, 0)
	assert.ErrorIs(t, err, models.ErrInvalidMove)
}

func TestPlayToDiscardPile(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	game.Players[0].Hand = &models.Pile{
		Cards: []int{1, 2, 3, 4, 5},
	}

	assert.Equal(t, 0, game.Turn)
	err := game.PlayToDiscardPile(0, 0, 0)
	assert.NoError(t, err)
	assert.Len(t, game.Players[0].Hand.Cards, 4)
	assert.Len(t, game.Players[0].DiscardPile[0].Cards, 1)
	assert.Equal(t, 1, game.Turn)
}
