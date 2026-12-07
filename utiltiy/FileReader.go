package utility

import (
	"os"
	"strconv"
	"strings"
)

func ReadFileAsString(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return string(data)
}

func ReadGrid(path string) [][]rune {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	lines := strings.Split(strings.TrimRight(string(data), "\r\n"), "\n")
	grid := make([][]rune, len(lines))
	for y, line := range lines {
		grid[y] = []rune(line)
	}
	return grid
}

func ReadFileAsList(path string, seperator string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), seperator)
}

func ReadFileAsIntList(path string, seperator string) []int {
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	stringList := strings.Split(strings.TrimSpace(string(data)), seperator)
	intList := make([]int, 0, len(stringList))

	for _, p := range stringList {
		value, err := strconv.Atoi(p)
		if err != nil {
			panic(err)
		}

		intList = append(intList, value)
	}

	return intList
}

const (
	NewLine = "\n"
	Comma   = ","
)
