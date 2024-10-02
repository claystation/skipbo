package models

type Game struct {
	Players    []*Player
	Deck       *Pile
	ScorePiles []Pile
	Turn       int
}
