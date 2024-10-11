package models

import (
	"errors"
	"math/rand"
)

var (
	// Pile is empty error
	ErrPileEmpty = errors.New("pile is empty")
)

type Pile struct {
	Cards []int
}

func NewDeck() *Pile {
	deck := &Pile{}
	deck.GenerateCards(0, 18)
	for i := 1; i <= 12; i++ {
		deck.GenerateCards(i, 12)
	}
	deck.Shuffle()
	return deck
}

func (p *Pile) AddCard(card int) {
	p.Cards = append(p.Cards, card)
}

func (p *Pile) AddPile(pile Pile) {
	p.Cards = append(p.Cards, pile.Cards...)
}

func (p *Pile) GenerateCards(card int, amount int) {
	for i := 0; i < amount; i++ {
		p.AddCard(card)
	}
}

func (p *Pile) Shuffle() {
	for i := range p.Cards {
		j := i + rand.Intn(len(p.Cards)-i)
		p.Cards[i], p.Cards[j] = p.Cards[j], p.Cards[i]
	}
}

func (p *Pile) DrawCard() (int, error) {
	if len(p.Cards) == 0 {
		return -1, ErrPileEmpty
	}
	card := p.Cards[0]
	p.Cards = p.Cards[1:]
	return card, nil
}

func (p *Pile) PlayCard(index int) (int, error) {
	if index < 0 || index >= len(p.Cards) {
		return -1, errors.New("invalid index")
	}
	card := p.Cards[index]
	p.Cards = append(p.Cards[:index], p.Cards[index+1:]...)
	return card, nil
}
