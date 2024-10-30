package models

import (
	"errors"

	"github.com/google/uuid"
)

var (
	ErrNotPlayersTurn   = errors.New("not the player's turn")
	ErrInvalidPlayer    = errors.New("invalid player")
	ErrInvalidCard      = errors.New("invalid card")
	ErrInvalidScorePile = errors.New("invalid score pile")
)

type Game struct {
	ID         uuid.UUID
	Players    []*Player
	Deck       *Pile
	ScorePiles []ScorePile
	Turn       int
}

func NewGame(players []*Player) Game {
	if len(players) < 2 || len(players) > 6 {
		panic("Invalid number of players")
	}
	game := Game{
		ID:         uuid.New(),
		Players:    players,
		Deck:       NewDeck(),
		ScorePiles: make([]ScorePile, 4),
		Turn:       0,
	}
	stockPileSize := 30
	if len(game.Players) > 4 {
		stockPileSize = 20
	}
	for i := range game.Players {
		if game.Players[i].Hand == nil {
			game.Players[i].Hand = &Pile{}
		}
		hand, err := game.Deck.DrawPile(5)
		if err != nil {
			panic("Deck is empty")
		}
		game.Players[i].Hand.AddPile(hand)

		stockPile, err := game.Deck.DrawPile(stockPileSize)
		if err != nil {
			panic("Deck is empty")
		}
		game.Players[i].StockPile.AddPile(stockPile)
	}
	return game
}

func (g *Game) PlayFromHand(player, handIndex, scorePile int) error {
	if player > len(g.Players)-1 || player < 0 {
		return ErrInvalidPlayer
	}

	if g.Turn != player {
		return ErrNotPlayersTurn
	}

	card, err := g.Players[player].Hand.GetCard(handIndex)
	if err != nil {
		return err
	}

	if scorePile > 3 || scorePile < 0 {
		return ErrInvalidScorePile
	}

	lastCard := g.ScorePiles[scorePile].GetLastCard()

	if card == 0 {
		_, err := g.Players[player].Hand.PlayCard(handIndex)
		if err != nil {
			return err
		}
		g.ScorePiles[scorePile].AddCard(lastCard + 1)
		return nil
	}

	if lastCard+1 != card {
		return ErrInvalidCard
	}
	playCard, err := g.Players[player].Hand.PlayCard(handIndex)
	if err != nil {
		return err
	}
	g.ScorePiles[scorePile].AddCard(playCard)

	return nil
}
