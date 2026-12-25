package rummikub

import (
	"errors"
	"fmt"
	"math/rand"
)

// Config holds the tunable rules so variants stay possible.
type Config struct {
	Players     int
	RackSize    int
	InitialMeld int
}

// Player counts supported by the rules.
const (
	MinPlayers = 2
	MaxPlayers = 4
)

// NoWinner is Game.Winner while the game is still running.
const NoWinner = -1

// DefaultConfig returns the standard rules for the given number of players.
func DefaultConfig(players int) Config {
	return Config{Players: players, RackSize: 14, InitialMeld: 30}
}

// Validate checks that the config is playable and the pool is not empty after the deal.
func (c Config) Validate() error {
	switch {
	case c.Players < MinPlayers || c.Players > MaxPlayers:
		return fmt.Errorf("players must be %d-%d, got %d", MinPlayers, MaxPlayers, c.Players)
	case c.RackSize < 1:
		return errors.New("rack size must be positive")
	case c.InitialMeld < 0:
		return errors.New("initial meld must not be negative")
	case c.RackSize > (TileCount-1)/c.Players: // Players*RackSize >= TileCount, checked without overflow
		return errors.New("deck too small: the pool must hold at least one tile after dealing")
	}
	return nil
}

// Game is the full, unredacted game state.
type Game struct {
	Config  Config
	Racks   [][]Tile // by seat, in the order the tiles were received
	Table   [][]Tile // every set is an ordered list
	Pool    []Tile   // the next tile drawn is the last element
	Opened  []bool   // by seat: has made the opening play
	Current int
	First   int // starting seat, used for the final tie-break
	Winner  int // NoWinner (-1) while running

	passes  int     // passes in a row; when it reaches the number of players the game is blocked
	tallies []tally // by seat, counted as moves are accepted; see stats.go
}

// New deals a new game. The same config and seed always produce the same game.
func New(cfg Config, seed int64) (*Game, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	rng := rand.New(rand.NewSource(seed))
	deck := NewDeck()
	rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })

	g := &Game{
		Config: cfg,
		Racks:  make([][]Tile, cfg.Players),
		Table:  make([][]Tile, 0),
		Opened: make([]bool, cfg.Players),
		Winner: NoWinner,
	}
	for seat := range g.Racks {
		g.Racks[seat] = take(&deck, cfg.RackSize)
	}
	g.Pool = deck
	g.First = rng.Intn(cfg.Players)
	g.Current = g.First
	return g, nil
}

// take removes the last n tiles of *deck and returns them as a fresh slice.
func take(deck *[]Tile, n int) []Tile {
	d := *deck
	out := make([]Tile, n)
	copy(out, d[len(d)-n:])
	*deck = d[:len(d)-n]
	return out
}
