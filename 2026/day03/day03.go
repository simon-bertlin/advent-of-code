package main

import (
	utility "advent-of-code/utiltiy"
	"fmt"
)

type point struct{ x, y int }

func main() {
	path := "2026/day03/data/input.txt"
	input := utility.ReadGrid(path)
	points := map[point]struct{}{}
	maxX := 0
	result := 0
	for ypos, line := range input {
		for xpos, char := range line {
			if char == '#' {
				points[point{xpos, ypos}] = struct{}{}
				if xpos > maxX {
					maxX = xpos
				}
			}
		}
	}

	for edgeToInvestigate := range points {
		for i := edgeToInvestigate.x + 1; i <= maxX; i++ {
			sideLength := i - edgeToInvestigate.x
			p := point{i, edgeToInvestigate.y}
			_, rightCornerFound := points[p]

			if rightCornerFound {
				p2 := point{edgeToInvestigate.x, edgeToInvestigate.y + sideLength} // bottom left
				_, bottomLeftCornerFound := points[p2]
				p3 := point{edgeToInvestigate.x + sideLength, edgeToInvestigate.y + sideLength} // bottom right
				_, bottomRightCornerFound := points[p3]

				if bottomLeftCornerFound && bottomRightCornerFound {
					result += 1
				}
			}
		}
	}

	fmt.Print(result)
}
