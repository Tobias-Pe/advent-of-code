package util

import (
	"fmt"
	"math"
)

type Coordinate struct {
	I, J int
}

func (c Coordinate) String() string {
	return fmt.Sprintf("(%d, %d)", c.I, c.J)
}

func (c Coordinate) GetNeighbours() []Coordinate {
	return []Coordinate{{c.I + 1, c.J}, {c.I - 1, c.J}, {c.I, c.J + 1}, {c.I, c.J - 1}}
}

func (c Coordinate) GetNeighbours8() []Coordinate {
	return append(c.GetNeighbours(), Coordinate{c.I + 1, c.J + 1}, Coordinate{c.I - 1, c.J + 1}, Coordinate{c.I + 1, c.J - 1}, Coordinate{c.I - 1, c.J - 1})
}

func (c Coordinate) IsValid(iLen, jLen int) bool {
	return c.I >= 0 && c.J >= 0 && c.I < iLen && c.J < jLen
}

func (c Coordinate) Add(dI, dJ int) Coordinate {
	return Coordinate{c.I + dI, c.J + dJ}
}

func (c Coordinate) Left() Coordinate {
	return Coordinate{c.I, c.J - 1}
}

func (c Coordinate) Right() Coordinate {
	return Coordinate{c.I, c.J + 1}
}

func (c Coordinate) Up() Coordinate {
	return Coordinate{c.I - 1, c.J}
}

func (c Coordinate) Down() Coordinate {
	return Coordinate{c.I + 1, c.J}
}

func (c Coordinate) RectangleArea(other Coordinate) int {
	return int((math.Abs(float64(other.I-c.I)) + 1) * (math.Abs(float64(other.J-c.J)) + 1))
}

func (c Coordinate) Distance(other Coordinate) (int, int) {
	return int(math.Abs(float64(c.I - other.I))), int(math.Abs(float64(c.J - other.J)))
}
