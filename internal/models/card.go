package models

import "math/rand"

type Card struct {
	Value int `json:"value"`
}

type CardPile struct {
	cards []Card
}

func (c *CardPile) GenerateCards(value int, amount int) {
	if c.cards == nil {
		c.cards = make([]Card, 0)
	}
	for i := 0; i < amount; i++ {
		c.cards = append(c.cards, Card{Value: value})
	}
}

func (c *CardPile) GetCards() []Card {
	return c.cards
}

func (c *CardPile) GetLastCard() Card {
	return c.cards[len(c.cards)-1]
}

func (c *CardPile) PutCards(card ...Card) {
	c.cards = append(c.cards, card...)
}

func (c *CardPile) TakeCard() Card {
	card := c.cards[0]
	c.cards = c.cards[1:]
	return card
}

type Deck struct {
	Cards CardPile
}

func NewDeck() *Deck {
	deck := &Deck{
		Cards: CardPile{},
	}
	deck.Cards.GenerateCards(0, 18)
	for i := 1; i <= 12; i++ {
		deck.Cards.GenerateCards(i, 12)
	}
	deck.Shuffle()
	return deck
}

func (d *Deck) Shuffle() {
	rand.Shuffle(len(d.Cards.cards), func(i, j int) {
		d.Cards.cards[i], d.Cards.cards[j] = d.Cards.cards[j], d.Cards.cards[i]
	})
}

func (d *Deck) TakeCard() Card {
	return d.Cards.TakeCard()
}

func (d *Deck) GetCards() []Card {
	return d.Cards.GetCards()
}
