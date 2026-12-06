package main

import (
	"fmt"
	"math"
	"time"

	"github.com/Tobias-Pe/advent-of-code/util"
)

func topXIDs(x int, ids []int) []int {
	idCounts := make(map[int]int)
	for _, id := range ids {
		idCounts[id]++
	}
	result := make([]int, x)
	for i := range x {
		currID, maxC := -1, -1
		for id := range idCounts {
			if idCounts[id] > maxC {
				currID = id
				maxC = idCounts[id]
			}
		}
		result[i] = currID
		delete(idCounts, currID)
	}
	return result
}

func minXIDs(x int, ids []int) []int {
	idCounts := make(map[int]int)
	for _, id := range ids {
		idCounts[id]++
	}
	result := make([]int, x)
	for i := range x {
		currID, minC := -1, math.MaxInt
		for id := range idCounts {
			if idCounts[id] < minC {
				currID = id
				minC = idCounts[id]
			}
		}
		result[i] = currID
		delete(idCounts, currID)
	}
	return result
}

func main() {
	start := time.Now()

	ids := util.ReadInts("day1/input.txt")

	topIDs := topXIDs(3, ids)
	fmt.Println(topIDs)
	fmt.Println(topIDs[0] * topIDs[1] * topIDs[2])

	minIDs := minXIDs(3, ids)
	fmt.Println(minIDs)
	fmt.Println(minIDs[0] * minIDs[1] * minIDs[2])

	fmt.Println("Finished in", time.Since(start))
}
