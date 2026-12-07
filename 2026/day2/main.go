package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/Tobias-Pe/advent-of-code/util"
)

var colors = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func colorIndex(c rune) int {
	idx := slices.Index(colors, c)
	if idx == -1 {
		panic("unreachable")
	}
	return idx
}

func prevIndex(c rune) int {
	idx := slices.Index(colors, c)
	if idx == -1 {
		panic("unreachable")
	}
	idx--
	if idx < 0 {
		return idx + len(colors)
	}
	return idx
}

func dist(from, to int) int {
	d := 0
	for i := from; i != to || d == 0; {
		d++
		i = (i + 1) % len(colors)
	}
	return d
}

type Robot struct {
	instructions []rune
	instrCount   map[rune]int
	curr         rune
	traveledDist int
}

func NewRobot(instructions []rune) *Robot {
	r := &Robot{
		instructions: instructions,
		curr:         'r',
		instrCount:   make(map[rune]int),
	}
	for _, ins := range instructions {
		r.instrCount[ins]++
	}
	return r
}

func (r *Robot) Run() {
	for _, instruction := range r.instructions {
		next := instruction
		traveledDist := dist(colorIndex(r.curr), colorIndex(next))
		r.traveledDist += traveledDist
		//fmt.Printf("%c %c %d %d\n", colors[r.curr], colors[next], traveledDist, r.traveledDist)
		r.curr = next
	}
}

func (r *Robot) DistanceMaxxing() {
	for len(r.instrCount) > 0 {
		next := r.curr
		for _, ok := r.instrCount[next]; !ok; _, ok = r.instrCount[next] {
			next = colors[prevIndex(next)]
		}
		r.instrCount[next]--
		if r.instrCount[next] == 0 {
			delete(r.instrCount, next)
		}
		traveledDist := dist(colorIndex(r.curr), colorIndex(next))
		r.traveledDist += traveledDist
		r.curr = next
	}
}

func main() {
	start := time.Now()

	is := util.ReadRunes("day2/input.txt")

	r := NewRobot(is)
	r.Run()
	fmt.Println("Robot Traveled:", r.traveledDist)

	sprinter := NewRobot(is)
	sprinter.DistanceMaxxing()
	fmt.Println("Sprinter Traveled:", sprinter.traveledDist)

	fmt.Println("Finished in", time.Since(start))
}
