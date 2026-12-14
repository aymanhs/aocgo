package main

import (
	"fmt"
	"strconv"
	"strings"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	var buttons []func(int) int
	for _, b := range strings.Fields(kit.Input()) {
		b = strings.Trim(b, "[]")
		n, _ := strconv.Atoi(strings.TrimLeft(b, "*/"))
		switch {
		case b == "oct":
			buttons = append(buttons, func(v int) int { n, _ := strconv.Atoi(fmt.Sprintf("%o", v)); return n })
		case b == "bksp":
			buttons = append(buttons, func(v int) int { return v / 10 })
		case strings.Contains(b, "->"):
			from, to, _ := strings.Cut(b, "->")
			buttons = append(buttons, func(v int) int {
				n, _ := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(v), from, to))
				return n
			})
		case b[0] == '*':
			buttons = append(buttons, func(v int) int { return v * n })
		case b[0] == '/':
			buttons = append(buttons, func(v int) int { return v / n })
		default:
			buttons = append(buttons, func(v int) int {
				if v == 0 {
					return n
				}
				n, _ := strconv.Atoi(strconv.Itoa(v) + b)
				return n
			})
		}
	}
	// a press that would exceed four digits does nothing (part 2 only)
	next := func(limit bool) func(int) []int {
		return func(v int) []int {
			var out []int
			for _, f := range buttons {
				if w := f(v); !limit || w <= 9999 {
					out = append(out, w)
				}
			}
			return out
		}
	}
	sum := func(m map[int]int) int {
		t := 0
		for v := range m {
			t += v
		}
		return t
	}
	kit.P1(sum(kit.Reach([]int{0}, next(false), 3)))
	kit.P2(sum(kit.Reach([]int{0}, next(true), -1)))
}
