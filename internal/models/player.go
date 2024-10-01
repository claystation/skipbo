package models

type Player struct {
	Name         string
	Hand         CardPile
	StockPile    CardPile
	DiscardPiles []CardPile
}

func NewPlayer(name string) *Player {
	p := &Player{
		Name:         name,
		Hand:         CardPile{},
		StockPile:    CardPile{},
		DiscardPiles: make([]CardPile, 4, 4),
	}
	return p
}
