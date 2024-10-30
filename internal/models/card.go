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

func (p *Pile) Size() int {
	return len(p.Cards)
}

func (p *Pile) AddCard(card int) {
	p.Cards = append(p.Cards, card)
}

func (p *Pile) AddPile(pile *Pile) {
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
	if p.Size() == 0 {
		return -1, ErrPileEmpty
	}
	card := p.Cards[0]
	p.Cards = p.Cards[1:]
	return card, nil
}

func (p *Pile) DrawPile(amount int) (*Pile, error) {
	if p.Size() < amount {
		return nil, ErrPileEmpty
	}
	pile := &Pile{
		Cards: p.Cards[:amount],
	}
	p.Cards = p.Cards[amount:]
	return pile, nil
}

func (p *Pile) GetCard(index int) (int, error) {
	if index < 0 || index >= len(p.Cards) {
		return -1, ErrInvalidCard
	}
	return p.Cards[index], nil
}

func (p *Pile) PlayCard(index int) (int, error) {
	card, err := p.GetCard(index)
	if err != nil {
		return -1, err
	}
	p.Cards = append(p.Cards[:index], p.Cards[index+1:]...)
	return card, nil
}

type ScorePile struct {
	Pile
}

func (p *ScorePile) GetLastCard() int {
	if len(p.Cards) == 0 {
		return 0
	}
	return p.Cards[len(p.Cards)-1]
}
