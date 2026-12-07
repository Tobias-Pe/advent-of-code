package main

import (
	"fmt"
	"time"

	"github.com/Tobias-Pe/advent-of-code/util"
)

type Color int

const (
	r Color = iota
	o
	y
	g
	b
	v
	cLen
)

func Translate(c rune) Color {
	switch c {
	case 'r':
		return r
	case 'o':
		return o
	case 'y':
		return y
	case 'g':
		return g
	case 'b':
		return b
	case 'v':
		return v
	default:
		panic("unreachable")
	}
}

func Reverse(c Color) rune {
	switch c {
	case r:
		return 'r'
	case o:
		return 'o'
	case y:
		return 'y'
	case g:
		return 'g'
	case b:
		return 'b'
	case v:
		return 'v'
	default:
		panic("unreachable")
	}
}

func (c Color) Val() int {
	return int(c)
}

func (c Color) Dist(next Color) int {
	dist := 0
	for i := c.Val(); i != next.Val() || dist == 0; {
		dist++
		i++
		i = i % cLen.Val()
	}
	return dist
}

type Robot struct {
	instructions []rune
	curr         Color
	traveledDist int
}

func NewRobot(instructions []rune) *Robot {
	return &Robot{
		instructions: instructions,
		curr:         r,
	}
}

func (r *Robot) Run() {
	for _, instruction := range r.instructions {
		next := Translate(instruction)
		traveledDist := r.curr.Dist(next)
		r.traveledDist += traveledDist
		fmt.Printf("%c %c %d %d\n", Reverse(r.curr), Reverse(next), traveledDist, r.traveledDist)
		r.curr = next
	}
}

func main() {
	start := time.Now()

	is := util.ReadRunes("day2/input.txt")
	r := NewRobot(is)
	r.Run()

	fmt.Println("Robot Traveled:", r.traveledDist)

	fmt.Println("Finished in", time.Since(start))
}
