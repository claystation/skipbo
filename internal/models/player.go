package models

type Player struct {
	Name string
	Hand *Pile
}

func NewPlayer(name string) Player {
	return Player{
		Name: name,
		Hand: &Pile{},
	}
}
