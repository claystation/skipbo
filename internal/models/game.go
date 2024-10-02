package models

type Game struct {
	Players   []Player
	Deck      Deck
	ScorePile []Card
}
