package main

import (
	"fmt"
	"os"

	"github.com/abu-bilaall/aoc/2025/day01"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: go run ./cmd/aoc2025 <day>")
		os.Exit(2)
	}

	var (
		input  []byte
		err    error
		p1, p2 int
	)

	switch os.Args[1] {
	case "day01":
		input, err = os.ReadFile("2025/inputs/day01.txt")
		if err == nil {
			p1, p2 = day01.Solve(string(input))
		}
	default:
		err = fmt.Errorf("unknown day %q", os.Args[1])
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(p1, p2)
}
