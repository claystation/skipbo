package awards

import "testing"

// Equally deserving players tie-break on who finished closer, not on the seat number.
func TestTiesGoToTheCloserFinisher(t *testing.T) {
	claims := make([][]Claim, 3)
	for seat := range claims {
		claims[seat] = make([]Claim, 4)
		claims[seat][0] = Claim{Strength: 1} // everyone tied for the first award
		for j := 1; j < 4; j++ {
			claims[seat][j] = Claim{Strength: FallbackStrength}
		}
	}
	if got := Assign(claims, []int{0, 1, 2})[0]; got != 0 {
		t.Fatalf("first in order should take the tied award, got award %d", got)
	}
	pick := Assign(claims, []int{2, 0, 1})
	if pick[2] != 0 || pick[0] == 0 || pick[1] == 0 {
		t.Fatalf("seat 2 is first in order and should hold award 0: %v", pick)
	}
}

// Assign tries every combination, so it only suits a handful of seats and awards.
// Four seats with 22 awards, each seat with a claim to all of them, is the
// largest shape the Skip-Bo catalogue produces, and it must stay instant.
func TestAssignStaysCheap(t *testing.T) {
	const seats, nAwards = 4, 22
	claims := make([][]Claim, seats)
	order := make([]int, seats)
	for seat := range claims {
		order[seat] = seat
		claims[seat] = make([]Claim, nAwards)
		for j := range claims[seat] {
			claims[seat][j] = Claim{Strength: float64(j+1) / nAwards}
		}
	}
	pick := Assign(claims, order)
	if len(pick) != seats {
		t.Fatalf("got %d picks, want %d", len(pick), seats)
	}
	seen := map[int]bool{}
	for seat, j := range pick {
		if j < 0 || j >= nAwards || seen[j] {
			t.Fatalf("seat %d got award %d, which is out of range or shared: %v", seat, j, pick)
		}
		seen[j] = true
	}
}
