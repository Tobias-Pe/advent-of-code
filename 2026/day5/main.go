package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Tobias-Pe/advent-of-code/util"
)

type Button struct {
	name  string
	apply func(int) int
}

func toInt(value string) int {
	val, err := strconv.Atoi(value)
	if err != nil {
		panic("😭😿🥹")
	}
	return val
}

func div(val, by int) int {
	return val / by
}

func mul(val, by int) int {
	return val * by
}

func replace(val int, a, b string) int {
	return toInt(strings.ReplaceAll(strconv.Itoa(val), a, b))
}

func oct(val int) int {
	var res string
	quot, rem := val/8, val%8
	res += fmt.Sprintf("%d", rem)
	for quot != 0 {
		quot, rem = quot/8, quot%8
		res = fmt.Sprintf("%d", rem) + res
	}
	return toInt(res)
}

func appendVal(val, a int) int {
	return toInt(strconv.Itoa(val) + strconv.Itoa(a))
}

func bksp(val int) int {
	s := strconv.Itoa(val)
	if len(s) > 1 {
		runes := []rune(s)
		s = string(runes[:len(runes)-1])
	} else {
		s = "0"
	}
	return toInt(s)
}

func parseButtons(line string) []Button {
	var buttons []Button
	for token := range strings.FieldsSeq(line) {
		s := strings.Trim(token, "[]")
		var fn func(int) int
		switch {
		case s == "oct":
			fn = oct
		case s == "bksp":
			fn = bksp
		case strings.HasPrefix(s, "*"):
			n, _ := strconv.Atoi(s[1:])
			fn = func(val int) int { return mul(val, n) }
		case strings.HasPrefix(s, "/"):
			n, _ := strconv.Atoi(s[1:])
			fn = func(val int) int { return div(val, n) }
		case strings.Contains(s, "->"):
			a, b, _ := strings.Cut(s, "->")
			fn = func(val int) int { return replace(val, a, b) }
		default:
			n, _ := strconv.Atoi(s)
			fn = func(val int) int { return appendVal(val, n) }
		}
		buttons = append(buttons, Button{name: s, apply: fn})
	}
	return buttons
}

func main() {
	start := time.Now()

	lines := util.ReadLines("day5/input.txt")
	buttons := parseButtons(lines[0])
	fmt.Printf("P1: %d\n", outcomeSum(threeButtonCombinations(buttons)))
	fmt.Printf("P2: %d\n", outcomeSum(xButtonCombinations(buttons)))

	fmt.Println("Finished in", time.Since(start))
}

func outcomeSum(outcomes map[int]struct{}) int {
	sum := 0
	for val := range outcomes {
		sum += val
	}
	return sum
}

func threeButtonCombinations(buttons []Button) map[int]struct{} {
	outcomes := make(map[int]struct{})
	for _, b1 := range buttons {
		v1 := b1.apply(0)
		outcomes[v1] = struct{}{}
		for _, b2 := range buttons {
			v2 := b2.apply(v1)
			outcomes[v2] = struct{}{}
			for _, b3 := range buttons {
				outcomes[b3.apply(v2)] = struct{}{}
			}
		}
	}
	return outcomes
}

type Pair struct {
	val    int
	btnIdx int
}

func xButtonCombinations(buttons []Button) map[int]struct{} {
	outcomes := make(map[int]struct{})
	dp := make(map[Pair]struct{})
	recurseCombinations(0, outcomes, buttons, dp)
	return outcomes
}

func recurseCombinations(lastVal int, outcomes map[int]struct{}, buttons []Button, dp map[Pair]struct{}) {
	if _, ok := outcomes[lastVal]; ok {
		return
	}
	for btnIdx, btn := range buttons {
		if _, ok := dp[Pair{lastVal, btnIdx}]; ok {
			continue
		}
		dp[Pair{val: lastVal, btnIdx: btnIdx}] = struct{}{}
		currVal := btn.apply(lastVal)
		if currVal > 9999 || currVal == 0 {
			continue
		}
		recurseCombinations(currVal, outcomes, buttons, dp)
		outcomes[currVal] = struct{}{}
	}
}
