package main

import (
	"fmt"
	"math"
	"time"

	"github.com/Tobias-Pe/advent-of-code/util"
)

type Forest struct {
	grid map[util.Coordinate]string
	iLen int
	jLen int
}

func (f *Forest) CountTreeRecs() (int, int) {
	countStraight, countRotated := 0, 0
	for i := 0; i < f.iLen; i++ {
		for j := 0; j < f.jLen; j++ {
			dS, dR := f.CheckAndRemove(util.Coordinate{I: i, J: j})
			countStraight += dS
			countRotated += dR
		}
	}
	return countStraight, countRotated
}

func (f *Forest) CheckAndRemove(cord util.Coordinate) (int, int) {
	if f.grid[cord] == "." {
		return 0, 0
	}
	countStraight := 0
	for i := cord.I + 1; i < f.iLen; i++ {
		if f.IsRectStraight(cord, util.Coordinate{I: i, J: cord.J}) {
			countStraight++
		}
	}
	countRotated := 0
	for i := cord.I; i < f.iLen; i++ {
		for j := cord.J + 1; j < f.jLen; j++ {
			otherCord := util.Coordinate{I: i, J: j}
			if f.grid[otherCord] == "#" {
				if f.IsRectRotated(cord, otherCord) {
					countRotated++
				}
			}
		}
	}
	f.grid[cord] = "."
	return countStraight, countRotated
}

func (f *Forest) IsRectStraight(cord1, cord2 util.Coordinate) bool {
	if f.grid[cord1] == "." {
		return false
	}
	if f.grid[cord2] == "." {
		return false
	}
	dist, _ := cord1.Distance(cord2)
	dist = int(math.Abs(float64(dist)))
	if val, ok := f.grid[util.Coordinate{I: cord1.I, J: cord1.J + dist}]; !ok || val == "." {
		return false
	}
	if val, ok := f.grid[util.Coordinate{I: cord2.I, J: cord2.J + dist}]; !ok || val == "." {
		return false
	}
	return true
}

func (f *Forest) IsRectRotated(cord1, cord2 util.Coordinate) bool {
	if f.grid[cord1] == "." {
		return false
	}
	if f.grid[cord2] == "." {
		return false
	}
	distI, distJ := cord1.Distance(cord2)
	if f.grid[util.Coordinate{I: cord1.I + distJ, J: cord1.J - distI}] == "#" &&
		f.grid[util.Coordinate{I: cord2.I + distJ, J: cord2.J - distI}] == "#" {
		return true
	}
	return false
}

func main() {
	start := time.Now()

	fmt.Println("Day 3")
	fmt.Println("Example")

	grid, iLen, jLen := util.ReadGrid("day3/input-example.txt")
	f := Forest{grid, iLen, jLen}
	treeRecsStraight, treeRecsRotated := f.CountTreeRecs()
	fmt.Println("P1: Recs in Forest: ", treeRecsStraight)
	fmt.Println("P2: Recs in Forest: ", treeRecsRotated)

	fmt.Println("Real")

	grid, iLen, jLen = util.ReadGrid("day3/input.txt")
	f = Forest{grid, iLen, jLen}
	treeRecsStraight, treeRecsRotated = f.CountTreeRecs()
	fmt.Println("P1: Recs in Forest: ", treeRecsStraight)
	fmt.Println("P2: Recs in Forest: ", treeRecsRotated)

	fmt.Println("Finished in", time.Since(start))
}
