package main

import (
	"bufio"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Tobias-Pe/advent-of-code/util"
	"github.com/nfnt/resize"
	"golang.org/x/image/colornames"
)

type Edge struct {
	start, end util.Coordinate
}

func (e Edge) RayCrossing(p util.Coordinate) bool {
	startI := min(e.start.I, e.end.I)
	startJ := min(e.start.J, e.end.J)
	endJ := max(e.end.J, e.start.J)
	if startJ == endJ {
		return false
	}
	b := p.I < startI && startJ < p.J && p.J < endJ
	if b {
		return true
	}
	return false
}

type Rectangle struct {
	from, to util.Coordinate
}

func (r Rectangle) Edges() []Edge {
	return []Edge{
		{start: util.Coordinate{I: r.from.I, J: r.from.J}, end: util.Coordinate{I: r.from.I, J: r.to.J}},
		{start: util.Coordinate{I: r.from.I, J: r.from.J}, end: util.Coordinate{I: r.to.I, J: r.from.J}},
		{start: util.Coordinate{I: r.to.I, J: r.to.J}, end: util.Coordinate{I: r.from.I, J: r.to.J}},
		{start: util.Coordinate{I: r.to.I, J: r.to.J}, end: util.Coordinate{I: r.to.I, J: r.from.J}},
	}
}

func (r Rectangle) Points() []util.Coordinate {
	var pts []util.Coordinate
	for _, edge := range r.Edges() {
		minI := min(edge.start.I, edge.end.I)
		maxI := max(edge.start.I, edge.end.I)
		minJ := min(edge.start.J, edge.end.J)
		maxJ := max(edge.start.J, edge.end.J)
		for i := minI; i <= maxI; i++ {
			for j := minJ; j <= maxJ; j++ {
				pts = append(pts, util.Coordinate{I: i, J: j})
			}
		}
	}
	return pts
}

func (r Rectangle) Area() int {
	return r.from.RectangleArea(r.to)
}

type BigGrid struct {
	rtCoords   []util.Coordinate
	grid       map[util.Coordinate]string
	maxI, maxJ int
	edges      []Edge
}

func NewBigGrid(lines []string) *BigGrid {
	bg := &BigGrid{grid: make(map[util.Coordinate]string)}
	for _, line := range lines {
		args := strings.Split(line, ",")
		i, _ := strconv.Atoi(args[0])
		j, _ := strconv.Atoi(args[1])
		bg.rtCoords = append(bg.rtCoords, util.Coordinate{I: i, J: j})
		bg.maxI = max(bg.maxI, i)
		bg.maxJ = max(bg.maxJ, j)
	}

	for i, c := range bg.rtCoords {
		var nextC util.Coordinate
		if i < len(bg.rtCoords)-1 {
			nextC = bg.rtCoords[i+1]
		} else {
			nextC = bg.rtCoords[0]
		}
		bg.Paint(c, nextC)
	}
	return bg
}

func (bg *BigGrid) Paint(from, to util.Coordinate) {
	if to.I-from.I != 0 {
		dir := (to.I - from.I) / int(math.Abs(float64(to.I-from.I)))
		for i := from.I; ; i += dir {
			g := util.Coordinate{I: i, J: from.J}
			bg.grid[g] = "X"
			if i == to.I {
				break
			}
		}
	}
	if to.J-from.J != 0 {
		dir := (to.J - from.J) / int(math.Abs(float64(to.J-from.J)))
		for j := from.J; ; j += dir {
			g := util.Coordinate{I: from.I, J: j}
			bg.grid[g] = "X"
			if j == to.J {
				break
			}
		}
	}
	bg.grid[to] = "#"
	bg.grid[from] = "#"
	bg.edges = append(bg.edges, Edge{start: from, end: to})
}

func (bg *BigGrid) Print() {
	stamp := time.Now()
	rect := image.Rect(0, 0, bg.maxI+2, bg.maxJ+2)
	raw := image.NewRGBA(rect)

	//draw.Draw(
	//	raw,
	//	raw.Bounds(),
	//	&image.Uniform{colornames.Black},
	//	image.Point{},
	//	draw.Src,
	//)

	for k, v := range bg.grid {
		if !image.Pt(k.I, k.J).In(raw.Bounds()) {
			fmt.Println("OUT:", k.I, k.J)
			break
		}
		switch v {
		case "#":
			raw.SetRGBA(k.I, k.J, colornames.Red)
		case "X":
			raw.SetRGBA(k.I, k.J, colornames.Green)
		case ".":
			raw.SetRGBA(k.I, k.J, colornames.White)
		}
	}
	fmt.Println("Raw Written in ", time.Since(stamp))
	var m image.Image = raw
	if bg.maxI >= 7000 {
		m = resize.Resize(7000, 0, raw, resize.NearestNeighbor)
		fmt.Println("Resized")
	}
	_ = os.Remove("out.png")
	out, err := os.Create("out.png")
	if err != nil {
		panic(err)
	}
	w := bufio.NewWriter(out)
	err = png.Encode(w, m)
	if err != nil {
		panic(err)
	}
	w.Flush()
	err = out.Close()
	if err != nil {
		panic(err)
	}
}

func (bg *BigGrid) MaxRecP1() int {
	maxArea := 0
	maxComb := ""

	for _, rt := range bg.rtCoords {
		for _, oRt := range bg.rtCoords {
			area := rt.RectangleArea(oRt)
			if area > maxArea {
				maxArea = area
				maxComb = fmt.Sprintf("%v ➡️ %v", rt, oRt)
			}
		}
	}
	fmt.Println(maxComb)
	return maxArea
}

func (bg *BigGrid) MaxRecP2() int {
	type result struct {
		area int
		comb string
	}

	numWorkers := runtime.NumCPU()
	jobs := make(chan int, numWorkers)
	results := make(chan result, numWorkers)

	var wg sync.WaitGroup

	worker := func() {
		defer wg.Done()
		for i := range jobs {
			rt := bg.rtCoords[i]
			localMax := 0
			localComb := ""

			for _, oRt := range bg.rtCoords {
				if rt == oRt {
					continue
				}
				rec := &Rectangle{rt, oRt}
				if !bg.IsRecValid(rec) {
					continue
				}
				area := rec.Area()
				if area > localMax {
					localMax = area
					localComb = fmt.Sprintf("%v ➡️ %v", rt, oRt)
				}
			}

			if localMax > 0 {
				results <- result{localMax, localComb}
			}
		}
	}

	// start workers
	wg.Add(numWorkers)
	for i := 0; i < numWorkers; i++ {
		go worker()
	}

	// feed jobs
	go func() {
		for i := range bg.rtCoords {
			fmt.Printf("%d/%d\n", i, len(bg.rtCoords)-1)
			jobs <- i
		}
		close(jobs)
	}()

	// close results when done
	go func() {
		wg.Wait()
		close(results)
	}()

	maxArea := 0
	maxComb := ""

	for res := range results {
		if res.area > maxArea {
			maxArea = res.area
			maxComb = res.comb
		}
	}

	fmt.Println(maxComb)
	return maxArea
}

func (bg *BigGrid) IsRecValid(rec *Rectangle) bool {
	recPoints := rec.Points()
	for _, recPoint := range recPoints {
		rayCrossings := 0
		for _, polyEdge := range bg.edges {
			if polyEdge.RayCrossing(recPoint) {
				rayCrossings++
			}
		}
		if rayCrossings%2 == 0 {
			return false
		}
	}
	return true
}

func main() {
	start := time.Now()

	lines := readFile("day9/input.txt")
	bg := NewBigGrid(lines)
	fmt.Println("Part 01:", bg.MaxRecP1())
	fmt.Println("Part 02:", bg.MaxRecP2())
	bg.Print()

	fmt.Println("Finished in", time.Since(start))
}

func readFile(file string) []string {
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
