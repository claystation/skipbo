package models

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

var (
	ErrNotPlayersTurn     = errors.New("not the player's turn")
	ErrInvalidPlayer      = errors.New("invalid player")
	ErrInvalidMove        = errors.New("invalid move")
	ErrInvalidScorePile   = errors.New("invalid score pile")
	ErrInvalidDiscardPile = errors.New("invalid discard pile")
	ErrGameHasEnded       = errors.New("game has ended")
)

type Game struct {
	ID         uuid.UUID
	Players    []*Player
	Deck       *Deck
	ScorePiles []ScorePile
	Turn       int
	Winner     *Player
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

func (g *Game) PlayFromHand(player, handIndex, scorePileIndex int) error {
	if player > len(g.Players)-1 || player < 0 {
		return ErrInvalidPlayer
	}

	if g.Turn != player {
		return ErrNotPlayersTurn
	}

	if scorePileIndex > 3 || scorePileIndex < 0 {
		return ErrInvalidScorePile
	}

	if g.IsGameEnded() {
		return ErrGameHasEnded
	}

	card, err := g.Players[player].Hand.GetCard(handIndex)
	if err != nil {
		return err
	}

	lastCard := g.ScorePiles[scorePileIndex].GetLastCardValue()

	if card.IsSkipbo() {
		_, err := g.Players[player].Hand.PlayCard(handIndex)
		if err != nil {
			return err
		}
		card.SetValue(lastCard + 1)
		g.ScorePiles[scorePileIndex].AddCard(card)
		if g.ScorePiles[scorePileIndex].IsFull() {
			g.Deck.AddScorePile(g, scorePileIndex)
		}
		return nil
	}

	if lastCard+1 != card.GetValue() {
		return ErrInvalidMove
	}
	playCard, err := g.Players[player].Hand.PlayCard(handIndex)
	if err != nil {
		return err
	}
	g.ScorePiles[scorePileIndex].AddCard(playCard)

	if g.Players[player].Hand.IsEmpty() {
		newHand, err := g.Deck.DrawPile(5)
		if err != nil {
			return fmt.Errorf("failed to draw new hand: %w", err)
		}
		g.Players[player].Hand.AddPile(newHand)
	}
	if g.ScorePiles[scorePileIndex].IsFull() {
		g.Deck.AddScorePile(g, scorePileIndex)
	}
	return nil
}

func (g *Game) PlayFromDiscardPile(player, discardPileIndex, scorePileIndex int) error {
	if player > len(g.Players)-1 || player < 0 {
		return ErrInvalidPlayer
	}

	if g.Turn != player {
		return ErrNotPlayersTurn
	}

	if discardPileIndex > 3 || discardPileIndex < 0 {
		return ErrInvalidDiscardPile
	}

	if scorePileIndex > 3 || scorePileIndex < 0 {
		return ErrInvalidScorePile
	}

	if g.IsGameEnded() {
		return ErrGameHasEnded
	}

	discardPile := &g.Players[player].DiscardPile[discardPileIndex]

	card, err := discardPile.GetLastCard()
	if err != nil {
		return fmt.Errorf("failed to get last card from discard pile: %w", err)
	}

	scorePile := &g.ScorePiles[scorePileIndex]
	scorePileCard := scorePile.GetLastCardValue()

	if card.IsSkipbo() {
		_, err := discardPile.PlayCard(discardPile.Size() - 1)
		if err != nil {
			return err
		}
		card.SetValue(scorePileCard + 1)
		err = scorePile.AddCard(card)
		if err != nil {
			return fmt.Errorf("failed to add card to score pile: %w", err)
		}
		if g.ScorePiles[scorePileIndex].IsFull() {
			g.Deck.AddScorePile(g, scorePileIndex)
		}
		return nil
	}

	if card.GetValue()-scorePileCard != 1 {
		return ErrInvalidMove
	}

	playCard, err := discardPile.PlayCard(discardPile.Size() - 1)
	if err != nil {
		return fmt.Errorf("failed to draw card from discard pile: %w", err)
	}

	err = scorePile.AddCard(playCard)
	if err != nil {
		return fmt.Errorf("failed to add card to score pile: %w", err)
	}

	if g.ScorePiles[scorePileIndex].IsFull() {
		g.Deck.AddScorePile(g, scorePileIndex)
	}

	return nil
}

func (g *Game) PlayFromStockpile(player, scorePileIndex int) error {
	if player > len(g.Players)-1 || player < 0 {
		return ErrInvalidPlayer
	}

	if g.Turn != player {
		return ErrNotPlayersTurn
	}

	if scorePileIndex > 3 || scorePileIndex < 0 {
		return ErrInvalidScorePile
	}

	if g.IsGameEnded() {
		return ErrGameHasEnded
	}

	stockPile := &g.Players[player].StockPile
	card, err := stockPile.GetLastCard()
	if err != nil {
		return fmt.Errorf("failed to get last card from stock pile: %w", err)
	}

	scorePile := &g.ScorePiles[scorePileIndex]
	scorePileCard := scorePile.GetLastCardValue()

	if card.IsSkipbo() {
		_, err := stockPile.PlayCard(stockPile.Size() - 1)
		if err != nil {
			return err
		}
		card.SetValue(scorePileCard + 1)
		err = scorePile.AddCard(card)
		if err != nil {
			return fmt.Errorf("failed to add card to score pile: %w", err)
		}
		if stockPile.IsEmpty() {
			g.endGame()
		}
		if g.ScorePiles[scorePileIndex].IsFull() {
			g.Deck.AddScorePile(g, scorePileIndex)
		}
		if stockPile.IsEmpty() {
			fmt.Println("Stockpile is empty, game is won!")
			g.endGame()
		}
		return nil
	}

	if card.GetValue()-scorePileCard != 1 {
		return ErrInvalidMove
	}

	playCard, err := stockPile.PlayCard(stockPile.Size() - 1)
	if err != nil {
		return fmt.Errorf("failed to draw card from discard pile: %w", err)
	}

	err = scorePile.AddCard(playCard)
	if err != nil {
		return fmt.Errorf("failed to add card to score pile: %w", err)
	}

	if g.ScorePiles[scorePileIndex].IsFull() {
		g.Deck.AddScorePile(g, scorePileIndex)
	}

	if stockPile.IsEmpty() {
		fmt.Println("Stockpile is empty, game is won!")
		g.endGame()
	}

	return nil
}

func (g *Game) endGame() {
	g.Winner = g.Players[g.Turn]
}

func (g *Game) IsGameEnded() bool {
	return g.Winner != nil
}

func (g *Game) PlayToDiscardPile(player, handIndex, discardPileIndex int) error {
	if player > len(g.Players)-1 || player < 0 {
		return ErrInvalidPlayer
	}

	if g.Turn != player {
		return ErrNotPlayersTurn
	}

	if discardPileIndex > 3 || discardPileIndex < 0 {
		return ErrInvalidDiscardPile
	}

	if g.IsGameEnded() {
		return ErrGameHasEnded
	}

	card, err := g.Players[player].Hand.PlayCard(handIndex)
	if err != nil {
		return fmt.Errorf("error playing card from hand: %w", err)
	}

	discardPile := &g.Players[player].DiscardPile[discardPileIndex]
	discardPile.AddCard(card)

	handSize := g.Players[player].Hand.Size()
	pile, err := g.Deck.DrawPile(5 - handSize)
	if err != nil {
		return fmt.Errorf("failed to draw new hand: %w", err)
	}
	g.Players[player].Hand.AddPile(pile)

	g.nextTurn()
	return nil
}

func (g *Game) nextTurn() {
	g.Turn = (g.Turn + 1) % len(g.Players)
	fmt.Printf("Next Turn: %d\n", g.Turn)
}
