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

func TestShufflePile(t *testing.T) {
	deck := models.Pile{}
	deck.GenerateCards(5, 5)
	deck.GenerateCards(6, 6)
	newDeck := models.Pile{}
	newDeck.GenerateCards(5, 5)
	newDeck.GenerateCards(6, 6)
	assert.Equal(t, deck.Cards, newDeck.Cards)
	deck.Shuffle()
	assert.NotEqual(t, deck.Cards, newDeck.Cards)
}

func TestDrawCard(t *testing.T) {
	deck := models.Pile{}
	deck.GenerateCards(5, 5)
	card, err := deck.DrawCard()
	assert.Nil(t, err)
	assert.Equal(t, 5, card)
	assert.Len(t, deck.Cards, 4)
}

func TestDrawCardEmpty(t *testing.T) {
	deck := models.Pile{}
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
