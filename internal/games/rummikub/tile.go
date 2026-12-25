// Package rummikub is the pure Rummikub rules engine: no I/O, deterministic given a seed.
package rummikub

// Tile is a Rummikub tile id, 0-105. See docs/rummikub.md for the id layout.
type Tile int

const (
	// TileCount is the number of tiles in a full set: two of each number in four colours, plus two jokers.
	TileCount = 106
	// Colours is the number of colours a numbered tile can have.
	Colours = 4
	// MaxValue is the highest tile number.
	MaxValue = 13

	copies       = 2
	numbered     = copies * Colours * MaxValue // 104 numbered tiles; ids below this are not jokers
	tilesPerCopy = Colours * MaxValue
)

// Valid reports whether t is a tile id in 0..TileCount-1.
func Valid(t Tile) bool { return t >= 0 && t < TileCount }

// IsJoker reports whether t is one of the two jokers.
func IsJoker(t Tile) bool { return t >= numbered && t < TileCount }

// Colour returns the colour of a numbered tile, 0-3, or -1 for a joker or an invalid id.
func Colour(t Tile) int {
	if !Valid(t) || IsJoker(t) {
		return -1
	}
	return int(t%tilesPerCopy) / MaxValue
}

// Value returns the number of a numbered tile, 1-13, or 0 for a joker or an invalid id.
func Value(t Tile) int {
	if !Valid(t) || IsJoker(t) {
		return 0
	}
	return int(t%MaxValue) + 1
}

// NewDeck returns the unshuffled 106 tiles in id order.
func NewDeck() []Tile {
	deck := make([]Tile, 0, TileCount)
	for t := range Tile(TileCount) {
		deck = append(deck, t)
	}
	return deck
}
