package rummikub

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite web/src/games/rummikub/set-cases.json from the set cases")

// setCasesPath is the file the web client reads, relative to this package.
const setCasesPath = "../../../web/src/games/rummikub/set-cases.json"

// Colours in id order; a numbered tile is id = copy*52 + colour*13 + value-1.
const (
	black = iota
	blue
	orange
	red
)

// The two jokers.
const (
	joker1 Tile = 104
	joker2 Tile = 105
)

// tile is a numbered tile from the first copy.
func tile(colour, value int) Tile { return Tile(colour*MaxValue + value - 1) }

// tile2 is a numbered tile from the second copy.
func tile2(colour, value int) Tile { return tile(colour, value) + tilesPerCopy }

type setCase struct {
	name   string
	tiles  []Tile
	kind   Kind
	points int
}

func setCases() []setCase {
	return []setCase{
		{"group of three colours of 5", []Tile{tile(red, 5), tile(blue, 5), tile(black, 5)}, Group, 15},
		{"group of four colours of 13", []Tile{tile(black, 13), tile(blue, 13), tile(orange, 13), tile(red, 13)}, Group, 52},
		{"group with two red 5s", []Tile{tile(red, 5), tile2(red, 5), tile(blue, 5)}, Invalid, 0},
		{"group with the same tile twice", []Tile{tile(red, 5), tile(red, 5), tile(blue, 5)}, Invalid, 0},
		{"run of red 3, 4, 5", []Tile{tile(red, 3), tile(red, 4), tile(red, 5)}, Run, 12},
		{"run of red 1 to 13", redRun(1, 13), Run, 91},
		{"run wrapping from 13 to 1", []Tile{tile(red, 12), tile(red, 13), tile(red, 1)}, Invalid, 0},
		{"run listed high to low", []Tile{tile(red, 5), tile(red, 4), tile(red, 3)}, Invalid, 0},
		{"run with a colour change", []Tile{tile(red, 3), tile(blue, 4), tile(red, 5)}, Invalid, 0},
		{"joker first in run", []Tile{joker1, tile(red, 5), tile(red, 6)}, Run, 15},
		{"joker in the middle of a run", []Tile{tile(red, 5), joker1, tile(red, 7)}, Run, 18},
		{"joker would pass 13", []Tile{tile(red, 12), tile(red, 13), joker1}, Invalid, 0},
		{"joker would pass below 1", []Tile{joker1, tile(red, 1), tile(red, 2)}, Invalid, 0},
		{"two jokers at the end of a run", []Tile{tile(red, 5), joker1, joker2}, Run, 18},
		{"joker, red 5, joker", []Tile{joker1, tile(red, 5), joker2}, Group, 15},
		{"two jokers and a red 5", []Tile{joker1, joker2, tile(red, 5)}, Group, 15},
		{"red 13 and two jokers", []Tile{tile(red, 13), joker1, joker2}, Group, 39},
		{"red 1 and two jokers", []Tile{tile(red, 1), joker1, joker2}, Run, 6},
		{"two colours of 5 and two jokers", []Tile{tile(red, 5), tile(blue, 5), joker1, joker2}, Group, 20},
		{"two tiles", []Tile{tile(red, 5), tile(red, 6)}, Invalid, 0},
		{"empty list", []Tile{}, Invalid, 0},

		{"run of 14", append(redRun(1, 13), joker1), Invalid, 0},
		{"five tiles of 5 in a group", []Tile{tile(red, 5), tile(blue, 5), tile(black, 5), tile(orange, 5), joker1}, Invalid, 0},
		{"group with red 5 from both copies", []Tile{tile(red, 5), tile2(red, 5), joker1}, Invalid, 0},
		{"run with red 5 from both copies", []Tile{tile(red, 4), tile(red, 5), tile2(red, 5)}, Invalid, 0},
		{"group of four with one joker", []Tile{tile(red, 5), tile(blue, 5), tile(orange, 5), joker1}, Group, 20},
		{"joker at the low edge of a run", []Tile{joker1, tile(red, 2), tile(red, 3)}, Run, 6},
		{"joker at the high edge of a run", []Tile{tile(red, 11), tile(red, 12), joker1}, Run, 36},
		{"two jokers in the middle of a run", []Tile{tile(red, 4), joker1, joker2, tile(red, 7)}, Run, 22},
		{"two jokers pass 13", []Tile{tile(red, 11), tile(red, 12), joker1, joker2}, Invalid, 0},
		{"joker fills 1 of a run of 13", append([]Tile{joker1}, redRun(2, 13)...), Run, 91},
		{"three jokers", []Tile{joker1, joker2, joker1}, Invalid, 0},
		{"same joker twice in a group", []Tile{joker1, joker1, tile(red, 5)}, Invalid, 0},
		{"id above the last tile", []Tile{tile(red, 5), tile(blue, 5), Tile(TileCount)}, Invalid, 0},
		{"negative id", []Tile{Tile(-1), tile(blue, 5), tile(black, 5)}, Invalid, 0},
	}
}

// redRun returns the red tiles from low to high.
func redRun(low, high int) []Tile {
	var run []Tile
	for v := low; v <= high; v++ {
		run = append(run, tile(red, v))
	}
	return run
}

func TestEvaluate(t *testing.T) {
	for _, tc := range setCases() {
		kind, points := Evaluate(tc.tiles)
		if kind != tc.kind || points != tc.points {
			t.Errorf("%s: Evaluate = %v, %d; want %v, %d", tc.name, kind, points, tc.kind, tc.points)
		}
	}
}

func TestEvaluateGroupWinsTies(t *testing.T) {
	// Two jokers and a red 5 can be a group of 15 or a run of 4-6 worth 15.
	if kind, _ := Evaluate([]Tile{joker1, tile(red, 5), joker2}); kind != Group {
		t.Errorf("tie: got %v, want group", kind)
	}
}

// TestSetCasesFile keeps set-cases.json in step with the table above. Run
// `go test ./internal/games/rummikub -run TestSetCasesFile -update` to rewrite it.
func TestSetCasesFile(t *testing.T) {
	want := renderSetCases(t, setCases())
	path := filepath.FromSlash(setCasesPath)
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, want, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v (run with -update to create it)", err)
	}
	if string(got) != string(want) {
		t.Errorf("%s is stale: run `go test ./internal/games/rummikub -run TestSetCasesFile -update`", path)
	}
}

// renderSetCases writes the cases in the layout Prettier keeps unchanged: one
// object per case with its keys on separate lines, and each tile list on one line.
func renderSetCases(t *testing.T, cases []setCase) []byte {
	t.Helper()
	var b strings.Builder
	b.WriteString("[\n")
	for i, c := range cases {
		name, err := json.Marshal(c.name)
		if err != nil {
			t.Fatal(err)
		}
		kind, err := json.Marshal(c.kind.String())
		if err != nil {
			t.Fatal(err)
		}
		ids := make([]string, len(c.tiles))
		for j, tl := range c.tiles {
			ids[j] = strconv.Itoa(int(tl))
		}
		fmt.Fprintf(&b, "  {\n    \"name\": %s,\n    \"tiles\": [%s],\n    \"kind\": %s,\n    \"points\": %d\n  }", name, strings.Join(ids, ", "), kind, c.points)
		if i < len(cases)-1 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	b.WriteString("]\n")
	return []byte(b.String())
}

// FuzzEvaluate checks that arbitrary ids, including out-of-range ones, never
// panic, and that only invalid sets are worth nothing.
func FuzzEvaluate(f *testing.F) {
	f.Add([]byte{0, 43, 0, 17, 0, 4})
	f.Add([]byte{0, 104, 0, 105, 0, 43})
	f.Add([]byte{255, 255, 0, 106, 0, 0})
	f.Fuzz(func(t *testing.T, raw []byte) {
		set := make([]Tile, 0, len(raw)/2)
		for i := 0; i+1 < len(raw); i += 2 {
			// Map to -2..107 so both edges of the valid range get exercised.
			set = append(set, Tile((int(raw[i])<<8|int(raw[i+1]))%(TileCount+4)-2))
		}
		kind, points := Evaluate(set)
		if kind == Invalid {
			if points != 0 {
				t.Errorf("invalid set %v worth %d", set, points)
			}
			return
		}
		if len(set) < minSet || len(set) > maxRun || points <= 0 {
			t.Errorf("%v set %v with %d points", kind, set, points)
		}
	})
}
