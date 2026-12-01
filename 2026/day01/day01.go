package main

import (
	utility "advent-of-code/utiltiy"
	"cmp"
	"fmt"
	"maps"
	"slices"
)

func main() {
	input := utility.ReadFileAsIntList("2026/day01/data/input.txt", utility.NewLine)
	mappedInput := map[int]int{}

	for _, value := range input {
		mappedInput[value]++
	}

	keys := slices.Collect(maps.Keys(mappedInput))
	keysLength := len(keys)
	slices.SortFunc(keys, func(a, b int) int { return cmp.Compare(mappedInput[b], mappedInput[a]) })

	result := keys[0] * keys[1] * keys[2]
	result2 := keys[keysLength-1] * keys[keysLength-2] * keys[keysLength-3]

	fmt.Println("Result1 =", result)
	fmt.Println("Result1 =", result2)
}
