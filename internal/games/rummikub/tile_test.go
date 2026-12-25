package rummikub

import "testing"

func TestTileEdges(t *testing.T) {
	tests := []struct {
		tile   Tile
		colour int
		value  int
		joker  bool
	}{
		{0, 0, 1, false},
		{12, 0, 13, false},
		{13, 1, 1, false},
		{51, 3, 13, false},
		{52, 0, 1, false},
		{103, 3, 13, false},
		{104, -1, 0, true},
		{105, -1, 0, true},
	}
	for _, tc := range tests {
		if got := Colour(tc.tile); got != tc.colour {
			t.Errorf("Colour(%d) = %d, want %d", tc.tile, got, tc.colour)
		}
		if got := Value(tc.tile); got != tc.value {
			t.Errorf("Value(%d) = %d, want %d", tc.tile, got, tc.value)
		}
		if got := IsJoker(tc.tile); got != tc.joker {
			t.Errorf("IsJoker(%d) = %v, want %v", tc.tile, got, tc.joker)
		}
	}
}

func TestValid(t *testing.T) {
	for _, tc := range []struct {
		tile Tile
		want bool
	}{{-1, false}, {0, true}, {105, true}, {106, false}} {
		if got := Valid(tc.tile); got != tc.want {
			t.Errorf("Valid(%d) = %v, want %v", tc.tile, got, tc.want)
		}
	}
}

func TestInvalidIDHasNoColourOrValue(t *testing.T) {
	if Colour(106) != -1 || Value(106) != 0 {
		t.Errorf("invalid id: Colour %d, Value %d", Colour(106), Value(106))
	}
}

func TestNewDeckComposition(t *testing.T) {
	deck := NewDeck()
	if len(deck) != TileCount {
		t.Fatalf("deck has %d tiles, want %d", len(deck), TileCount)
	}
	type key struct{ colour, value int }
	perKey := map[key]int{}
	jokers := 0
	for i, tile := range deck {
		if tile != Tile(i) {
			t.Fatalf("deck[%d] = %d, want id order", i, tile)
		}
		if IsJoker(tile) {
			jokers++
			continue
		}
		perKey[key{Colour(tile), Value(tile)}]++
	}
	if jokers != 2 {
		t.Errorf("%d jokers, want 2", jokers)
	}
	if len(perKey) != Colours*MaxValue {
		t.Errorf("%d colour/value pairs, want %d", len(perKey), Colours*MaxValue)
	}
	for k, n := range perKey {
		if n != 2 {
			t.Errorf("colour %d value %d occurs %d times, want 2", k.colour, k.value, n)
		}
	}
}
