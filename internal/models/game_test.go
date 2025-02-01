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

	game.Players[0].Hand = models.Pile{
		Cards: []*models.Card{},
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

	game.Players[0].Hand = GenerateSequentialPile(5)

	lastCard := game.ScorePiles[0].GetLastCardValue()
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

	game.Players[0].Hand = GenerateSequentialPile(5)
	game.Players[0].Hand.Cards[0] = models.NewSkipbo()
	game.ScorePiles[1] = GenerateScorePile(4)

	lastCard := game.ScorePiles[1].GetLastCardValue()
	assert.Equal(t, 4, lastCard)

	err := game.PlayFromHand(0, 2, 1)
	assert.Error(t, err)
	assert.Len(t, game.Players[0].Hand.Cards, 5)
	assert.Len(t, game.ScorePiles[1].Cards, 4)

	err = game.PlayFromHand(0, 0, 1)
	assert.NoError(t, err)
	assert.Len(t, game.Players[0].Hand.Cards, 4)
	assert.Len(t, game.ScorePiles[1].Cards, 5)

	lastCard = game.ScorePiles[1].GetLastCardValue()
	assert.Equal(t, 5, lastCard)
	assert.NoError(t, err)
}

func TestPlayInvalidMove(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	card, _ := models.NewNumberCard(1)
	game.ScorePiles[0].AddCard(card)
	game.Players[1].Hand = GenerateSequentialPile(5)

	game.Players[0].Hand = GenerateSequentialPile(5)
	lastCard := game.ScorePiles[0].GetLastCardValue()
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

	game.Players[0].Hand = GenerateSequentialPile(5)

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

	tenCard, _ := models.NewNumberCard(10)
	game.Players[0].DiscardPile[0].Pile = GenerateRandomPile(2)
	game.Players[0].DiscardPile[0].AddCard(tenCard)

	oneCard, _ := models.NewNumberCard(1)
	game.Players[0].DiscardPile[1].Pile = GenerateRandomPile(2)
	game.Players[0].DiscardPile[1].AddCard(oneCard)

	lastCard := game.ScorePiles[0].GetLastCardValue()
	assert.Equal(t, 0, lastCard)

	err := game.PlayFromDiscardPile(0, 0, 0)
	assert.Error(t, err)
	assert.Len(t, game.Players[0].DiscardPile[0].Cards, 3)
	assert.Len(t, game.ScorePiles[0].Cards, 0)

	err = game.PlayFromDiscardPile(0, 1, 0)
	assert.NoError(t, err)
	assert.Len(t, game.Players[0].DiscardPile[1].Cards, 2)
	assert.Len(t, game.ScorePiles[0].Cards, 1)
	assert.Equal(t, game.ScorePiles[0].Size(), game.ScorePiles[0].GetLastCardValue())
}

func TestPlaySkipboFromDiscardPile(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	skipBo := models.NewSkipbo()
	game.Players[0].DiscardPile[0].Pile = GenerateRandomPile(2)
	game.Players[0].DiscardPile[0].AddCard(skipBo)

	game.ScorePiles[1] = GenerateScorePile(4)
	lastCard := game.ScorePiles[1].GetLastCardValue()
	assert.Equal(t, 4, lastCard)

	err := game.PlayFromDiscardPile(0, 0, 1)
	assert.NoError(t, err)
	assert.Len(t, game.Players[0].DiscardPile[0].Cards, 2)
	assert.Len(t, game.ScorePiles[1].Cards, 5)
	assert.Equal(t, 5, game.ScorePiles[1].GetLastCardValue())
}

func TestInvalidPlayFromDiscardPile(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	tenCard, _ := models.NewNumberCard(10)
	game.Players[0].DiscardPile[0].Pile = GenerateRandomPile(2)
	game.Players[0].DiscardPile[0].AddCard(tenCard)

	oneCard, _ := models.NewNumberCard(1)
	game.Players[0].DiscardPile[1].Pile = GenerateRandomPile(2)
	game.Players[0].DiscardPile[1].AddCard(oneCard)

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
	deckSize := game.Deck.Size()
	game.Players[0].Hand = GenerateSequentialPile(5)

	assert.Equal(t, 0, game.Turn)
	err := game.PlayToDiscardPile(0, 0, 0)
	assert.NoError(t, err)
	assert.Len(t, game.Players[0].Hand.Cards, 5)
	assert.Equal(t, deckSize-1, game.Deck.Size())
	assert.Len(t, game.Players[0].DiscardPile[0].Cards, 1)
	assert.Equal(t, 1, game.Turn)
}

func TestPlayFromStockPile(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	oneCard, _ := models.NewNumberCard(1)
	stockpile := &game.Players[0].StockPile
	stockpile.Cards[stockpile.Size()-1] = oneCard

	fiveCard, _ := models.NewNumberCard(5)
	stockpileTwo := &game.Players[1].StockPile
	stockpileTwo.Cards[stockpileTwo.Size()-1] = fiveCard

	lastCard := game.ScorePiles[0].GetLastCardValue()
	assert.Equal(t, 0, lastCard)

	err := game.PlayFromStockpile(1, 1)
	assert.Error(t, err)
	assert.Len(t, game.Players[0].StockPile.Cards, 30)
	assert.Len(t, game.ScorePiles[0].Cards, 0)

	err = game.PlayFromStockpile(0, 0)
	assert.NoError(t, err)
	assert.Len(t, game.Players[0].StockPile.Cards, 29)
	assert.Len(t, game.ScorePiles[0].Cards, 1)
}

func TestPlaySkipboFromStockpile(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	skipBo := models.NewSkipbo()
	stockpile := &game.Players[0].StockPile
	stockpile.Cards[stockpile.Size()-1] = skipBo

	game.ScorePiles[0] = GenerateScorePile(4)
	lastCard := game.ScorePiles[0].GetLastCardValue()
	assert.Equal(t, 4, lastCard)

	err := game.PlayFromStockpile(0, 0)
	assert.NoError(t, err)
	assert.Len(t, game.Players[0].StockPile.Cards, 29)
	assert.Len(t, game.ScorePiles[0].Cards, 5)
	assert.Equal(t, 5, game.ScorePiles[0].GetLastCardValue())
}

func TestInvalidPlayFromStockPile(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	tenCard, _ := models.NewNumberCard(10)
	stockpile := &game.Players[0].StockPile
	stockpile.Cards[stockpile.Size()-1] = tenCard

	// Invalid player
	err := game.PlayFromStockpile(3, 0)
	assert.Error(t, err)

	// Not players turn
	err = game.PlayFromStockpile(1, 0)
	assert.Error(t, err)

	// Invalid score pile
	err = game.PlayFromStockpile(1, 5)
	assert.Error(t, err)

	// Invalid move
	err = game.PlayFromStockpile(0, 0)
	assert.ErrorIs(t, err, models.ErrInvalidMove)
}

func TestGameWinner(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	game.Players[0].Hand = GenerateSequentialPile(5)
	game.Players[0].StockPile = models.StockPile{
		Pile: GenerateSequentialPile(1),
	}

	assert.Nil(t, game.Winner)
	err := game.PlayFromStockpile(0, 0)
	assert.NoError(t, err)
	assert.NotNil(t, game.Winner)
	assert.Equal(t, "1", game.Winner.Name)

	err = game.PlayFromHand(0, 0, 1)
	assert.ErrorIs(t, err, models.ErrGameHasEnded)
}

func TestResetScorePile(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})
	deckCount := game.Deck.Size()
	game.ScorePiles[0] = GenerateScorePile(11)
	game.ScorePiles[1] = GenerateScorePile(11)
	game.ScorePiles[2] = GenerateScorePile(11)

	game.Players[0].Hand = GenerateSequentialPile(4)
	game.Players[0].Hand.AddCard(models.NewSkipbo())
	game.Players[0].StockPile.AddCard(models.NewSkipbo())
	game.Players[0].DiscardPile[0].AddCard(models.NewSkipbo())

	assert.Len(t, game.ScorePiles[0].Cards, 11)
	err := game.PlayFromStockpile(0, 0)
	assert.NoError(t, err)
	assert.Empty(t, game.ScorePiles[0].Cards)
	assert.Equal(t, deckCount+12, game.Deck.Size())

	assert.Len(t, game.ScorePiles[1].Cards, 11)
	err = game.PlayFromHand(0, 4, 1)
	assert.NoError(t, err)
	assert.Empty(t, game.ScorePiles[1].Cards)
	assert.Equal(t, deckCount+24, game.Deck.Size())

	assert.Len(t, game.ScorePiles[2].Cards, 11)
	err = game.PlayFromDiscardPile(0, 0, 2)
	assert.NoError(t, err)
	assert.Empty(t, game.ScorePiles[2].Cards)
	assert.Equal(t, deckCount+36, game.Deck.Size())
}
