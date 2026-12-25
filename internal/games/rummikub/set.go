package rummikub

// Kind is what a set of tiles is worth as.
type Kind int

const (
	// Invalid is a list of tiles that is not a set.
	Invalid Kind = iota
	// Group is 3-4 tiles of one number in different colours.
	Group
	// Run is 3-13 consecutive numbers of one colour, listed low to high.
	Run
)

// Set size limits for a group and a run.
const (
	minSet   = 3
	maxGroup = 4
	maxRun   = 13
)

// String returns the lower-case name used in the shared test cases.
func (k Kind) String() string {
	switch k {
	case Group:
		return "group"
	case Run:
		return "run"
	default:
		return "invalid"
	}
}

// Evaluate reports whether tiles form a set and how many points it is worth.
// An invalid set is worth 0. If the tiles are both a valid group and a valid
// run, the one with more points wins; a tie is a group. Jokers take the place
// of the tile they stand for. Evaluate accepts any ids and never panics.
func Evaluate(set []Tile) (Kind, int) {
	if len(set) < minSet || len(set) > maxRun || !distinct(set) {
		return Invalid, 0
	}
	groupPts, groupOK := groupPoints(set)
	runPts, runOK := runPoints(set)
	switch {
	case groupOK && (!runOK || groupPts >= runPts):
		return Group, groupPts
	case runOK:
		return Run, runPts
	}
	return Invalid, 0
}

// distinct reports whether every id is valid and occurs once. The same tile
// cannot be used twice in one set.
func distinct(set []Tile) bool {
	var seen [TileCount]bool
	for _, t := range set {
		if !Valid(t) || seen[t] {
			return false
		}
		seen[t] = true
	}
	return true
}

// groupPoints returns the value times the number of tiles if set is a group.
// It needs at least one numbered tile, all of one value and in different colours.
func groupPoints(set []Tile) (int, bool) {
	if len(set) > maxGroup {
		return 0, false
	}
	value := 0
	var colours [Colours]bool
	for _, t := range set {
		if IsJoker(t) {
			continue
		}
		if value == 0 {
			value = Value(t)
		}
		if Value(t) != value || colours[Colour(t)] {
			return 0, false
		}
		colours[Colour(t)] = true
	}
	if value == 0 {
		return 0, false
	}
	return value * len(set), true
}

// runPoints returns the sum of the run if set is a run. The first numbered tile
// at index i with value v fixes the start at v-i; every tile must then fit
// start+index, and the run may not go below 1 or above 13.
func runPoints(set []Tile) (int, bool) {
	first := -1
	for i, t := range set {
		if IsJoker(t) {
			continue
		}
		if first < 0 {
			first = i
		} else if Colour(t) != Colour(set[first]) {
			return 0, false
		}
	}
	if first < 0 {
		return 0, false
	}
	start := Value(set[first]) - first
	end := start + len(set) - 1
	if start < 1 || end > MaxValue {
		return 0, false
	}
	for i, t := range set {
		if !IsJoker(t) && Value(t) != start+i {
			return 0, false
		}
	}
	return (start + end) * len(set) / 2, true
}
