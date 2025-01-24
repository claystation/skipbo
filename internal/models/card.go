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

func NewDeck() *Deck {
	deck := &Deck{}
	deck.GenerateCards(0, 18)
	for i := 1; i <= 12; i++ {
		deck.GenerateCards(i, 12)
	}
	deck.shuffle()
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

func (p *Pile) GetLastCard() (int, error) {
	if p == nil || len(p.Cards) == 0 {
		return -1, ErrPileEmpty
	}
	return p.Cards[p.Size()-1], nil
}

func (p *Pile) IsEmpty() bool {
	return p.Size() == 0
}

type ScorePile struct {
	Pile
}

func (sp *ScorePile) AddCard(card int) error {
	lastCard := sp.GetLastCard()
	if card == 0 && !sp.IsEmpty() {
		card = lastCard + 1
	} else if card == 0 && sp.Size() == 0 {
		card = 1
	}

	if card < 0 || card > 12 {
		return ErrInvalidCard
	}

	if card != lastCard+1 {
		return ErrInvalidMove
	}
	sp.Cards = append(sp.Cards, card)
	if card == 12 {
		sp.Cards = []int{}
	}

	return nil
}

func (sp *ScorePile) GetLastCard() int {
	if len(sp.Cards) == 0 {
		return 0
	}
	return sp.Cards[sp.Size()-1]
}

type DiscardPile struct {
	Pile
}

func (dp *DiscardPile) DrawCard() (int, error) {
	if dp.Size() == 0 {
		return -1, ErrPileEmpty
	}
	card := dp.Cards[dp.Size()-1]
	dp.Cards = dp.Cards[:dp.Size()-1]
	return card, nil
}

type Deck struct {
	Pile
}

func (d *Deck) DrawPile(amount int) (*Pile, error) {
	if d.Size() < amount {
		return nil, ErrPileEmpty
	}
	pile := &Pile{
		Cards: d.Cards[:amount],
	}
	d.Cards = d.Cards[amount:]
	return pile, nil
}

func (d *Deck) DrawCard() (int, error) {
	if d.Size() == 0 {
		return -1, ErrPileEmpty
	}
	card := d.Cards[0]
	d.Cards = d.Cards[1:]
	return card, nil
}

func (d *Deck) AddScorePile(pile *ScorePile) {
	d.Cards = append(d.Cards, pile.Cards...)
	d.shuffle()
}

func (d *Deck) shuffle() {
	for i := range d.Cards {
		j := i + rand.Intn(len(d.Cards)-i)
		d.Cards[i], d.Cards[j] = d.Cards[j], d.Cards[i]
	}
}
