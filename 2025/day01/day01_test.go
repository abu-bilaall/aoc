package day01

import "testing"

// TestSolve uses the example input and answer from the puzzle statement.
// Fill in want1/want2 once you have the example; keep real input out of tests.
func TestSolve(t *testing.T) {
	var input = `` // paste the puzzle's example input here
	var want1, want2 = 0, 0

	got1, got2 := Solve(input)
	if got1 != want1 || got2 != want2 {
		t.Fatalf("Solve() = (%d, %d), want (%d, %d)", got1, got2, want1, want2)
	}
}
