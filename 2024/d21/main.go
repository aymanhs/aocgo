package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

var numpad = map[byte]kit.Point{
	'7': {X: 0, Y: 0}, '8': {X: 1, Y: 0}, '9': {X: 2, Y: 0},
	'4': {X: 0, Y: 1}, '5': {X: 1, Y: 1}, '6': {X: 2, Y: 1},
	'1': {X: 0, Y: 2}, '2': {X: 1, Y: 2}, '3': {X: 2, Y: 2},
	'0': {X: 1, Y: 3}, 'A': {X: 2, Y: 3},
}
var dirpad = map[byte]kit.Point{
	'^': {X: 1, Y: 0}, 'A': {X: 2, Y: 0},
	'<': {X: 0, Y: 1}, 'v': {X: 1, Y: 1}, '>': {X: 2, Y: 1},
}

// paths returns the sensible ways to move a->b on a pad (horizontal first,
// vertical first), skipping any that cross the gap. Each ends with the press.
func paths(pad map[byte]kit.Point, gap kit.Point, a, b byte) []string {
	from, to := pad[a], pad[b]
	h := strings.Repeat(">", max(0, to.X-from.X)) + strings.Repeat("<", max(0, from.X-to.X))
	v := strings.Repeat("v", max(0, to.Y-from.Y)) + strings.Repeat("^", max(0, from.Y-to.Y))
	var out []string
	if (kit.Point{X: to.X, Y: from.Y}) != gap {
		out = append(out, h+v+"A")
	}
	if (kit.Point{X: from.X, Y: to.Y}) != gap && h != "" && v != "" {
		out = append(out, v+h+"A")
	}
	return out
}

type key struct {
	seq   string
	depth int
}

func main() {
	kit.Init()
	defer kit.Done()

	// presses needed by the human to get seq typed on a directional pad `depth` robots away
	cost := kit.Memo(func(self func(key) int, k key) int {
		if k.depth == 0 {
			return len(k.seq)
		}
		t, prev := 0, byte('A')
		for i := 0; i < len(k.seq); i++ {
			t += cheapest(paths(dirpad, kit.Point{}, prev, k.seq[i]), func(p string) int { return self(key{p, k.depth - 1}) })
			prev = k.seq[i]
		}
		return t
	})
	solve := func(robots int) int {
		total := 0
		for _, code := range kit.Lines() {
			n, prev := 0, byte('A')
			for i := 0; i < len(code); i++ {
				n += cheapest(paths(numpad, kit.Point{X: 0, Y: 3}, prev, code[i]), func(p string) int { return cost(key{p, robots}) })
				prev = code[i]
			}
			total += n * kit.Ints(code)[0]
		}
		return total
	}
	kit.P1(solve(2))
	kit.P2(solve(25))
}

func cheapest(ps []string, f func(string) int) int {
	best := -1
	for _, p := range ps {
		if c := f(p); best < 0 || c < best {
			best = c
		}
	}
	return best
}
