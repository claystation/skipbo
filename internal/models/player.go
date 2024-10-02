package models

type Player struct {
	Name      string
	Hand      []Card
	StockPile []Card
}

func NewPlayer(name string) *Player {
	return &Player{
		Name:      name,
		Hand:      make([]Card, 0, 5),
		StockPile: make([]Card, 0),
	}
}
