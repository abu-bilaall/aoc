package day01

import (
	"slices"
	"strconv"
	"strings"
)

// Solve parses input once and returns (part1, part2).
// Replace the body with real logic; keep the signature stable.
func Solve(input string) (part1, part2 int) {
	// TODO: parse input, compute both parts.
	// parse input and exract <part1>...</part1> contents
	// turn em into slice of strings and pass into computePass.. func
	var inputSlice, part1Input []string 
	inputSlice = strings.Split(input, "\n")
	var part1EndIndex int
	part1EndIndex = slices.Index(inputSlice, "</part1>")
	part1Input = inputSlice[1:part1EndIndex]
	part1 = computePasswordToSecretEntrance(part1Input)
	return part1, 0
}

func computePasswordToSecretEntrance(rotations []string) (passwordInteger int) {
	var currentPoint int
	currentPoint = 50
	for _, rotation := range rotations {
		var direction rune
		for _, r := range rotation {
			direction = r
			break
		}

		if direction == 'L' {
			var destLeftPoint int
			if point, err := strconv.Atoi(rotation[1:]); err == nil {
				destLeftPoint = point
			} else {
				continue
			}
			
			currentPoint = turnLeft(currentPoint, destLeftPoint)
			if currentPoint == 0 {
				passwordInteger++
			}
		}

		if direction == 'R' {
			var destRightPoint int
			if point, err := strconv.Atoi(rotation[1:]); err == nil {
				destRightPoint = point
			} else {
				continue
			}

			currentPoint = turnRight(currentPoint, destRightPoint)
			if currentPoint == 0 {
				passwordInteger++
			}
		}
	}

	return passwordInteger
}

func turnLeft(startPoint, destPoint int) (newPoint int) {
	newPoint = startPoint - destPoint
	if newPoint < 0 {
		newPoint += 100
	}
	return newPoint
}

func turnRight(startPoint, destPoint int) (newPoint int) {
	newPoint = startPoint + destPoint
	if newPoint > 100 {
		newPoint -= 100
	}
	return newPoint
}