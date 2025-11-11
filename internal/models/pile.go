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

// Pile represents a collection of Cards
type Pile struct {
	Cards []*Card
}

// Size returns the number of cards in the Pile
func (p *Pile) Size() int {
	return len(p.Cards)
}

// AddCard adds a Card to the Pile
func (p *Pile) AddCard(card *Card) {
	p.Cards = append(p.Cards, card)
}

// AddPile adds all cards from another Pile to this Pile
func (p *Pile) AddPile(pile *Pile) {
	p.Cards = append(p.Cards, pile.Cards...)
}

// GetCard returns the Card at the specified index in the Pile
func (p *Pile) GetCard(index int) (*Card, error) {
	if index < 0 || index >= len(p.Cards) {
		return nil, ErrInvalidCard
	}
	return p.Cards[index], nil
}

// PlayCard removes and returns the Card at the specified index in the Pile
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

// GetLastCard returns the last Card in the Pile
func (p *Pile) GetLastCard() (*Card, error) {
	if p == nil || len(p.Cards) == 0 {
		return nil, ErrPileEmpty
	}
	return p.Cards[p.Size()-1], nil
}

// IsEmpty returns true if the Pile has no Cards
func (p *Pile) IsEmpty() bool {
	return p.Size() == 0
}

// ScorePile represents a Pile used for scoring in the game
type ScorePile struct {
	Pile
}

// AddCard adds a Card to the Score Pile if it follows the game rules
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

// GetLastCardValue returns the value of the last card in the score Pile
// or 0 if the pile is empty.
func (sp *ScorePile) GetLastCardValue() int {
	if sp.IsEmpty() {
		return 0
	}
	return sp.Cards[sp.Size()-1].GetValue()
}

// IsFull returns true if the Score Pile has 12 Cards
func (sp *ScorePile) IsFull() bool {
	return sp.Size() == 12
}

// ValidateMove checks if a Card can be added to the Score Pile
func (sp *ScorePile) ValidateMove(card *Card) bool {
	if card.IsSkipbo() {
		return true
	}
	if sp.GetLastCardValue()+1 == card.GetValue() {
		return true
	}
	return false
}

// DiscardPile represents a Pile used for discarding in the game
type DiscardPile struct {
	Pile
}

// PlayCard removes and returns the top Card from the Discard Pile
func (db *DiscardPile) PlayCard() (*Card, error) {
	if db.IsEmpty() {
		return nil, ErrPileEmpty
	}
	card := db.Cards[db.Size()-1]
	db.Cards = db.Cards[:db.Size()-1]
	return card, nil
}

// Deck represents the main deck of Cards in the game
type Deck struct {
	Pile
}

// NewDeck creates and returns a new shuffled Deck
func NewDeck() *Deck {
	deck := &Deck{}
	deck.generateSkipbo(18)
	for i := range 13 {
		deck.generateCards(i, 12)
	}
	deck.shuffle()

	return deck
}

// generateCards adds the specified amount of number cards with the given value to the Deck
func (d *Deck) generateCards(cardValue int, amount int) error {
	for range amount {
		card, err := NewNumberCard(cardValue)
		if err != nil {
			return err
		}
		d.AddCard(card)
	}
	return nil
}

// generateSkipbo adds the specified amount of Skipbo cards to the Deck
func (d *Deck) generateSkipbo(amount int) error {
	for range amount {
		d.AddCard(NewSkipbo())
	}
	return nil
}

// DrawPile removes and returns a Pile of the specified amount of Cards from the Deck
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

// DrawCard removes and returns the top Card from the Deck
func (d *Deck) DrawCard() (*Card, error) {
	if d.Size() == 0 {
		return nil, ErrPileEmpty
	}
	card := d.Cards[d.Size()-1]
	d.Cards = d.Cards[:d.Size()-1]
	return card, nil
}

// AddScorePile adds the Cards from the specified Score Pile back into the Deck and shuffles it
func (d *Deck) AddScorePile(g *Game, scorePileIndex int) {
	d.Cards = append(d.Cards, g.ScorePiles[scorePileIndex].Cards...)
	g.ScorePiles[scorePileIndex] = ScorePile{}
	d.shuffle()
}

// shuffle randomizes the order of Cards in the Deck
func (d *Deck) shuffle() {
	for i := range d.Cards {
		j := i + rand.Intn(len(d.Cards)-i)
		d.Cards[i], d.Cards[j] = d.Cards[j], d.Cards[i]
	}
}

// StockPile is the pile which the player needs to get rid of to win the game
type StockPile struct {
	Pile
}

// PlayCard removes and returns the top Card from the Stock Pile
func (sp *StockPile) PlayCard() (*Card, error) {
	if sp.IsEmpty() {
		return nil, ErrPileEmpty
	}
	card := sp.Cards[sp.Size()-1]
	sp.Cards = sp.Cards[:sp.Size()-1]
	return card, nil
}
