package models

import "github.com/google/uuid"

type Game struct {
	ID         uuid.UUID
	Players    []*Player
	Deck       *Pile
	ScorePiles []Pile
	Turn       int
}

func NewGame(players []*Player) Game {
	game := Game{
		ID:         uuid.New(),
		Players:    players,
		Deck:       NewDeck(),
		ScorePiles: make([]Pile, 4),
		Turn:       0,
	}
	for i := range game.Players {
		if game.Players[i].Hand == nil {
			game.Players[i].Hand = &Pile{}
		}
		for j := 0; j < 5; j++ {
			card, _ := game.Deck.DrawCard()
			game.Players[i].Hand.AddCard(card)
		}
	}
	return game
}
