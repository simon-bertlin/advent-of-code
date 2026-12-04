package main

import (
	utility "advent-of-code/utiltiy"
	"cmp"
	"fmt"
	"slices"
)

func main() {
	path := "2026/day02/data/input2.txt"
	input := utility.ReadFileAsString(path)
	longestPath := findLongestPath(input)
	solve(longestPath)
}

func findLongestPath(input string) string {
	chars := []rune(input)
	var nums []int
	m := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	inv := map[int]rune{0: 'r', 1: 'o', 2: 'y', 3: 'g', 4: 'b', 5: 'v'}

	for _, c := range chars {
		nums = append(nums, m[c])
	}

	nums = sortInDescendingOrderWithZerosFirst(nums)

	var longestPath string

	for _, c := range nums {
		longestPath += string(inv[c])
	}

	return longestPath
}

func sortInDescendingOrderWithZerosFirst(nums []int) []int {
	slices.SortFunc(nums, func(a, b int) int {
		if a == 0 && b == 0 {
			return 0
		}
		if a == 0 {
			return -1
		}
		if b == 0 {
			return 1
		}
		return cmp.Compare(b, a)
	})
	return nums
}

func solve(input string) {
	chars := []rune(input)
	m := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	var previous int = 0
	var current int = 0
	var result int = 0

	for _, c := range chars {
		current = m[c]
		distance := current - previous
		if distance <= 0 {
			distance += 6
		}
		result += distance
		previous = current
	}
	fmt.Println(result)
}
