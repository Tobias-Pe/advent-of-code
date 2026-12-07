package main

import (
	"fmt"
	"time"

	"github.com/Tobias-Pe/advent-of-code/util"
)

func main() {
	start := time.Now()

	util.ReadLines("dayX/input.txt")

	fmt.Println("Finished in", time.Since(start))
}
