package models

import (
	"errors"
	"math/rand"
)

var (
	// Pile is empty error
	ErrPileEmpty = errors.New("pile is empty")
	// Pile full error
	ErrPileFull = errors.New("pile is full")
)

type Pile struct {
	Cards []*Card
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
	} else if card.IsSkipbo() && sp.IsEmpty() {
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

func (sp *ScorePile) ValidateMove(card *Card) bool {
	if card.IsSkipbo() {
		return true
	}
	if sp.GetLastCardValue()+1 == card.GetValue() {
		return true
	}
	return false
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

func (db *DiscardPile) PlayCard() (*Card, error) {
	if db.IsEmpty() {
		return nil, ErrPileEmpty
	}
	card := db.Cards[db.Size()-1]
	db.Cards = db.Cards[:db.Size()-1]
	return card, nil
}

type Deck struct {
	Pile
}

func NewDeck() *Deck {
	deck := &Deck{}
	deck.generateSkipbo(18)
	for i := 1; i <= 12; i++ {
		deck.generateCards(i, 12)
	}
	deck.shuffle()
	return deck
}

func (d *Deck) generateCards(cardValue int, amount int) error {
	for i := 0; i < amount; i++ {
		card, err := NewNumberCard(cardValue)
		if err != nil {
			return err
		}
		d.AddCard(card)
	}
	return nil
}

func (d *Deck) generateSkipbo(amount int) error {
	for i := 0; i < amount; i++ {
		d.AddCard(NewSkipbo())
	}
	return nil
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
	card := d.Cards[d.Size()-1]
	d.Cards = d.Cards[:d.Size()-1]
	return card, nil
}

func (d *Deck) AddScorePile(g *Game, scorePileIndex int) {
	d.Cards = append(d.Cards, g.ScorePiles[scorePileIndex].Cards...)
	g.ScorePiles[scorePileIndex] = ScorePile{}
	d.shuffle()
}

func (d *Deck) shuffle() {
	for i := range d.Cards {
		j := i + rand.Intn(len(d.Cards)-i)
		d.Cards[i], d.Cards[j] = d.Cards[j], d.Cards[i]
	}
}

type StockPile struct {
	Pile
}

func (sp *StockPile) PlayCard() (*Card, error) {
	if sp.IsEmpty() {
		return nil, ErrPileEmpty
	}
	card := sp.Cards[sp.Size()-1]
	sp.Cards = sp.Cards[:sp.Size()-1]
	return card, nil
}
