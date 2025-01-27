package models

import (
	"errors"
	"math/rand"
)

var (
	// Pile is empty error
	ErrPileEmpty = errors.New("pile is empty")
	// Card is invalid error
	ErrInvalidCard = errors.New("invalid card")
	// Pile full error
	ErrPileFull = errors.New("pile is full")
)

type Card struct {
	value  int
	skipbo bool
}

func NewCard(value int, skipbo bool) (*Card, error) {
	if value < 0 || value > 12 {
		return nil, ErrInvalidCard
	}
	return &Card{
		value:  value,
		skipbo: skipbo,
	}, nil
}

func NewNumberCard(value int) (*Card, error) {
	if value < 1 || value > 12 {
		return nil, ErrInvalidCard
	}
	return &Card{
		value:  value,
		skipbo: false,
	}, nil
}

func NewSkipbo() *Card {
	card, _ := NewCard(0, true)
	return card
}

func (c *Card) GetValue() int {
	return c.value
}

func (c *Card) SetValue(value int) {
	if value < 0 || value > 12 {
		return
	}
	c.value = value
}

func (c *Card) IsSkipbo() bool {
	return c.skipbo
}

type Pile struct {
	Cards []*Card
}

func NewDeck() *Deck {
	deck := &Deck{}
	deck.GenerateSkipbo(18)
	for i := 1; i <= 12; i++ {
		deck.GenerateCards(i, 12)
	}
	deck.shuffle()
	return deck
}

func (p *Pile) Size() int {
	return len(p.Cards)
}

func (p *Pile) AddCard(card *Card) {
	p.Cards = append(p.Cards, card)
}

func (p *Pile) AddPile(pile *Pile) {
	p.Cards = append(p.Cards, pile.Cards...)
}

func (p *Pile) GenerateCards(cardValue int, amount int) error {
	for i := 0; i < amount; i++ {
		card, err := NewCard(cardValue, false)
		if err != nil {
			return err
		}
		p.AddCard(card)
	}
	return nil
}

func (p *Pile) GenerateSkipbo(amount int) error {
	for i := 0; i < amount; i++ {
		card, err := NewCard(0, true)
		if err != nil {
			return err
		}
		p.AddCard(card)
	}
	return nil
}

func (p *Pile) GetCard(index int) (*Card, error) {
	if index < 0 || index >= len(p.Cards) {
		return nil, ErrInvalidCard
	}
	return p.Cards[index], nil
}

func (p *Pile) PlayCard(index int) (*Card, error) {
	if p.IsEmpty() {
		return nil, ErrPileEmpty
	}

	card, err := p.GetCard(index)
	if err != nil {
		return nil, err
	}
	p.Cards = append(p.Cards[:index], p.Cards[index+1:]...)
	return card, nil
}

func (p *Pile) GetLastCard() (*Card, error) {
	if p == nil || len(p.Cards) == 0 {
		return nil, ErrPileEmpty
	}
	return p.Cards[p.Size()-1], nil
}

func (p *Pile) IsEmpty() bool {
	return p.Size() == 0
}

type ScorePile struct {
	Pile
}

func (sp *ScorePile) AddCard(card *Card) error {
	if card == nil {
		return ErrInvalidCard
	}
	if len(sp.Cards) == 12 {
		return ErrPileFull
	}
	lastCard := sp.GetLastCardValue()
	if card.IsSkipbo() && !sp.IsEmpty() {
		card.SetValue(lastCard + 1)
	} else if card.IsSkipbo() && sp.Size() == 0 {
		card.SetValue(1)
	}

	if card.GetValue() != lastCard+1 {
		return ErrInvalidMove
	}
	sp.Cards = append(sp.Cards, card)

	return nil
}

func (sp *ScorePile) GetLastCardValue() int {
	if sp.IsEmpty() {
		return 0
	}
	return sp.Cards[sp.Size()-1].GetValue()
}

func (sp *ScorePile) IsFull() bool {
	return sp.Size() == 12
}

type DiscardPile struct {
	Pile
}

func (dp *DiscardPile) DrawCard() (*Card, error) {
	if dp.Size() == 0 {
		return nil, ErrPileEmpty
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

func (d *Deck) DrawCard() (*Card, error) {
	if d.Size() == 0 {
		return nil, ErrPileEmpty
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
