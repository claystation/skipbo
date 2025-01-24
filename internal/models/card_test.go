package models_test

import (
	"testing"

	"github.com/claystation/skipbo/internal/models"
	"github.com/stretchr/testify/assert"
)

func TestNewDeck(t *testing.T) {
	deck := models.NewDeck()
	assert.Len(t, deck.Cards, 162)
	deckCounter := make(map[int]int)
	for _, card := range deck.Cards {
		deckCounter[card]++
	}
	assert.Equal(t, 18, deckCounter[0])
	for i := 1; i <= 12; i++ {
		assert.Equal(t, 12, deckCounter[i])
	}
}

func TestGenerateCards(t *testing.T) {
	pile := models.Pile{}
	pile.GenerateCards(1, 10)
	assert.Len(t, pile.Cards, 10)
}

func TestAddCard(t *testing.T) {
	pile := models.Pile{}
	pile.AddCard(1)
	assert.Len(t, pile.Cards, 1)
}

func TestAddPile(t *testing.T) {
	pile := &models.Pile{}
	pile.AddCard(1)
	pile2 := &models.Pile{}
	pile2.AddCard(2)
	pile.AddPile(pile2)
	assert.Len(t, pile.Cards, 2)
}

func TestDecksAreShuffled(t *testing.T) {
	deck := models.NewDeck()
	newDeck := models.NewDeck()
	assert.NotEqual(t, deck.Cards, newDeck.Cards)
}

func TestDrawCard(t *testing.T) {
	deck := models.Deck{}
	deck.GenerateCards(5, 5)
	card, err := deck.DrawCard()
	assert.Nil(t, err)
	assert.Equal(t, 5, card)
	assert.Len(t, deck.Cards, 4)
}

func TestDrawCardEmpty(t *testing.T) {
	deck := models.Deck{}
	card, err := deck.DrawCard()
	assert.Equal(t, -1, card)
	assert.NotNil(t, err)
}

func TestPlayCard(t *testing.T) {
	cards := []int{3, 0, 7, 10, 10}
	hand := models.Pile{
		Cards: cards,
	}
	assert.Equal(t, cards, hand.Cards)
	card, err := hand.PlayCard(2)
	assert.Nil(t, err)
	assert.Equal(t, 7, card)
	assert.Len(t, hand.Cards, 4)
	assert.Equal(t, []int{3, 0, 10, 10}, hand.Cards)
}

func TestPlayCardInvalidIndex(t *testing.T) {
	hand := models.Pile{}
	card, err := hand.PlayCard(0)
	assert.NotNil(t, err)
	assert.Equal(t, -1, card)
}

func TestGetLastCard(t *testing.T) {
	pile := models.Pile{
		Cards: []int{1, 2, 3, 4},
	}
	card, err := pile.GetLastCard()
	assert.Equal(t, 4, card)
	assert.NoError(t, err)

	emptyPile := models.Pile{
		Cards: []int{},
	}

	invalidCard, err := emptyPile.GetLastCard()
	assert.Equal(t, -1, invalidCard)
	assert.Error(t, err)
}

func TestAddCardToScorePile(t *testing.T) {
	pile := models.ScorePile{}
	err := pile.AddCard(1)
	assert.Len(t, pile.Cards, 1)
	assert.NoError(t, err)

	pile.Cards = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
	err = pile.AddCard(12)
	assert.Len(t, pile.Cards, 0)
	assert.NoError(t, err)

	pile = models.ScorePile{}
	err = pile.AddCard(0)
	assert.Len(t, pile.Cards, 1)
	assert.Equal(t, 1, pile.Cards[0])
	assert.NoError(t, err)

	err = pile.AddCard(0)
	assert.Len(t, pile.Cards, 2)
	assert.Equal(t, 2, pile.Cards[1])
	assert.NoError(t, err)

	err = pile.AddCard(-1)
	assert.Len(t, pile.Cards, 2)
	assert.Error(t, err)
	err = pile.AddCard(13)
	assert.Len(t, pile.Cards, 2)
	assert.Error(t, err)

	err = pile.AddCard(5)
	assert.Len(t, pile.Cards, 2)
	assert.Error(t, err)
}

func TestAddFullScorePileToDeck(t *testing.T) {
	game := models.NewGame([]*models.Player{
		models.NewPlayer("1"),
		models.NewPlayer("2"),
	})

	game.ScorePiles[0] = models.ScorePile{
		Pile: models.Pile{
			Cards: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11},
		},
	}

	assert.Len(t, game.ScorePiles[0].Cards, 11)
	assert.Len(t, game.Deck.Cards, 92)

	game.Players[0].Hand.Cards = []int{1, 2, 3, 4, 12}
	err := game.PlayFromHand(0, 4, 0)
	assert.NoError(t, err)

	assert.Len(t, game.ScorePiles[0].Cards, 0)
	assert.Len(t, game.Deck.Cards, 104)

}

func TestDrawCardFromDiscardPile(t *testing.T) {
	discardPile := models.DiscardPile{
		Pile: models.Pile{
			Cards: []int{1, 2, 3, 4},
		},
	}
	card, err := discardPile.DrawCard()
	assert.Equal(t, 4, card)
	assert.Len(t, discardPile.Cards, 3)
	assert.NoError(t, err)

	emptyPile := models.DiscardPile{
		Pile: models.Pile{
			Cards: []int{},
		},
	}
	card, err = emptyPile.DrawCard()
	assert.Equal(t, -1, card)
	assert.Error(t, err)
}
