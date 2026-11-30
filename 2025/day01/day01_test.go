package day01

import "testing"

// TestSolve uses the example input and answer from the puzzle statement.
// Fill in want1/want2 once you have the example; keep real input out of tests.
func TestSolve(t *testing.T) {
	var input = `
<part1>
L68
L30
R48
L5
R60
L55
L1
L99
R14
L82
</part1>` // paste the puzzle's example input here
	var want1, want2 = 3, 0

	got1, got2 := Solve(input)
	if got1 != want1 || got2 != want2 {
		t.Fatalf("Solve() = (%d, %d), want (%d, %d)", got1, got2, want1, want2)
	}
}
