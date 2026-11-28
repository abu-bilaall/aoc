# aoc

Advent of Code solutions in Go.

## Layout

- `2025/dayNN/dayNN.go`: `package dayNN`, `func Solve(input string) (part1, part2 int)`. Pure: no I/O.
- `2025/dayNN/dayNN_test.go`: tests `Solve` with the puzzle's example input and answer.
- `2025/inputs/dayNN.txt`: real puzzle input (gitignored).
- `cmd/aoc2025/main.go`: runner: reads input, calls `Solve`, prints both parts. Add a `case` per day.

## Workflow

1. Write `Solve` in `{year}/dayNN/dayNN.go`.
2. Paste the puzzle's example input
3. Wire up `dayNN_test.go` to test example answer.
3. `just test-day year day`: red until correct.
4. `just run year day` from the repo root computes real answer.