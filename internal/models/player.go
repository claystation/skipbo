package models

type Player struct {
	Name      string
	Hand      *Pile
	StockPile *Pile
}

func NewPlayer(name string) *Player {
	return &Player{
		Name:      name,
		Hand:      &Pile{},
		StockPile: &Pile{},
	}
}
