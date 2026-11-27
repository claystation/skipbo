package game

import (
	"errors"
	"fmt"
	"math/rand"
	"slices"
)

// Config holds the tunable rules so variants stay possible.
type Config struct {
	Players      int
	StockSize    int
	HandSize     int
	BuildPiles   int
	DiscardPiles int
}

// Player counts supported by the default rules.
const (
	MinPlayers = 2
	MaxPlayers = 4
)

// DefaultConfig returns the official rules for the given number of players.
func DefaultConfig(players int) Config {
	return Config{Players: players, StockSize: 30, HandSize: 5, BuildPiles: 4, DiscardPiles: 4}
}

// Validate checks that the config is playable and the deck can cover the initial deal.
func (c Config) Validate() error {
	switch {
	case c.Players < MinPlayers || c.Players > MaxPlayers:
		return fmt.Errorf("players must be %d-%d, got %d", MinPlayers, MaxPlayers, c.Players)
	case c.StockSize < 1 || c.HandSize < 1 || c.BuildPiles < 1 || c.DiscardPiles < 1:
		return errors.New("stock size, hand size and pile counts must be positive")
	case c.StockSize > DeckSize || c.HandSize > DeckSize: // also keeps the sum below from overflowing
		return errors.New("deck too small: stock or hand size exceeds the deck")
	case c.Players*(c.StockSize+c.HandSize) > DeckSize-c.HandSize:
		return errors.New("deck too small: the draw pile must hold at least one hand")
	}
	return nil
}

// Player is one player's private and public piles. The top of each pile is its last element.
type Player struct {
	Stock   []Card
	Hand    []Card
	Discard [][]Card
}

// Game is the full, unredacted game state.
type Game struct {
	Config  Config
	Players []Player
	// Build holds the cards of each build pile. A pile is always the sequence
	// 1..len, so the next card it needs is len+1; a pile reaching MaxValue is cleared.
	// A Wild is stored as Wild (0), not the number it stands for, so the
	// card-conservation check in Validate still sees 18 wilds.
	Build   [][]Card
	Draw    []Card // top is the last element
	Recycle []Card // completed build piles, reshuffled when Draw runs out
	Current int    // index of the player whose turn it is
	Winner  int    // index of the player who emptied their stock pile, or NoWinner

	passes  int // consecutive passes; a full round of them is a stalemate
	rng     *rand.Rand
	tallies []tally // per-seat counters behind Result; see stats.go
	result  *Result // computed once, when the game is won
}

// NoWinner is Game.Winner while the game is still running.
const NoWinner = -1

// New deals a new game. The same seed and config always produce the same game.
func New(cfg Config, seed int64) (*Game, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	rng := rand.New(rand.NewSource(seed))
	deck := NewDeck()
	shuffle(rng, deck)

	g := &Game{
		Config:  cfg,
		Players: make([]Player, cfg.Players),
		Build:   make([][]Card, cfg.BuildPiles),
		Winner:  NoWinner,
		rng:     rng,
	}
	for i := range g.Players {
		p := &g.Players[i]
		p.Stock = take(&deck, cfg.StockSize)
		p.Hand = take(&deck, cfg.HandSize)
		p.Discard = make([][]Card, cfg.DiscardPiles)
	}
	g.Draw = deck
	g.Current = rng.Intn(cfg.Players)
	return g, nil
}

// take removes and returns the last n cards of *deck as a fresh slice.
func take(deck *[]Card, n int) []Card {
	d := *deck
	out := slices.Clone(d[len(d)-n:])
	*deck = d[:len(d)-n]
	return out
}
