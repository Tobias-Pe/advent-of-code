package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/Tobias-Pe/advent-of-code/util"
)

type instruction struct {
	val string
}

func (inst instruction) minMatch() string {
	var pattern strings.Builder
	for _, r := range inst.val {
		pattern.WriteString(string(r))
		if inst.repeats(len(pattern.String())) {
			return pattern.String()
		}
	}
	return inst.val
}

func (inst instruction) repeats(size int) bool {
	seen := map[int]rune{}
	for i, char := range inst.val {
		if char == '?' {
			continue
		}
		col := i % size
		if prev, ok := seen[col]; ok && prev != char {
			return false
		}
		seen[col] = char
	}
	return true
}

func main() {
	start := time.Now()

	lines := util.ReadLines("day4/input.txt")

	sumMinMatches := 0
	for _, line := range lines {
		sumMinMatches += len(instruction{line}.minMatch())
	}

	fmt.Printf("P1: The sum of min matches is: %d\n", sumMinMatches)

	line := strings.Join(lines, "")
	line = strings.ReplaceAll(line, "\n", "")
	fmt.Printf("P2: The len of THE min match is: %d\n", len(instruction{line}.minMatch()))

	fmt.Println("Finished in", time.Since(start))
}
