package util

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func ReadLines(file string) []string {
	content, err := os.ReadFile(file)
	if err != nil {
		fmt.Printf("Error on reading file: %s", err.Error())
	}
	lines := string(content)
	lines = strings.ReplaceAll(lines, "\r\n", "\n")
	lines = strings.TrimSpace(lines)
	split := strings.Split(lines, "\n")
	return split
}

func ReadInts(file string) []int {
	lines := ReadLines(file)
	ints := make([]int, len(lines))
	for i, line := range lines {
		var err error
		ints[i], err = strconv.Atoi(line)
		if err != nil {
			panic(fmt.Sprintf("Error on converting to int (line %d): %s", i, line))
		}
	}
	return ints
}

func ReadRunes(file string) []rune {
	lines := ReadLines(file)
	var runes []rune
	for _, line := range lines {
		runes = append(runes, []rune(line)...)
	}
	return runes
}

func ReadStrings(file string) []string {
	lines := ReadLines(file)
	var s []string
	for _, line := range lines {
		s = append(s, line)
	}
	return s
}

func ReadGrid(file string) (grid map[Coordinate]string, iLen, jLen int) {
	lines := ReadLines(file)
	grid = make(map[Coordinate]string)
	for i, line := range lines {
		for j, r := range line {
			grid[Coordinate{i, j}] = string(r)
			jLen = max(j, jLen)
		}
		iLen = max(iLen, i)
	}
	return grid, iLen + 1, jLen + 1
}
