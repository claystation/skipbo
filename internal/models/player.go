package models

type Player struct {
	Name        string
	Hand        Pile
	StockPile   StockPile
	DiscardPile []DiscardPile
}

func NewPlayer(name string) *Player {
	return &Player{
		Name:        name,
		Hand:        Pile{},
		StockPile:   StockPile{},
		DiscardPile: make([]DiscardPile, 4),
	}
}
