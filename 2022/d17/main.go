package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

// rocks as rows of bits (bit 0 = leftmost column of a 4-wide box), bottom row first
var rocks = [][]uint8{
	{0b1111},
	{0b010, 0b111, 0b010},
	{0b111, 0b001, 0b001},
	{1, 1, 1, 1},
	{0b11, 0b11},
}

func main() {
	kit.Init()
	defer kit.Done()

	jets := strings.TrimSpace(kit.Input())
	// store each row as 7 bits, bit 6 = leftmost column; shift rocks to x=2
	shape := func(r []uint8, x int) []uint8 {
		w := 0
		for _, b := range r {
			for b>>w != 0 {
				w++
			}
		}
		out := make([]uint8, len(r))
		for i, b := range r {
			// bit 0 of the shape is its right edge -> column (x + w - 1 - bit)
			var v uint8
			for k := 0; k < w; k++ {
				if b>>k&1 == 1 {
					v |= 1 << (6 - (x + w - 1 - k))
				}
			}
			out[i] = v
		}
		return out
	}
	var rows []uint8
	ji := 0
	drop := func(n int) {
		r := shape(rocks[n%len(rocks)], 2)
		y := len(rows) + 3
		hit := func(r []uint8, y int) bool {
			for i, b := range r {
				if y+i < len(rows) && rows[y+i]&b != 0 {
					return true
				}
			}
			return false
		}
		for {
			var t []uint8
			ok := true
			for _, b := range r {
				if jets[ji%len(jets)] == '<' {
					ok = ok && b&0x40 == 0
					t = append(t, b<<1)
				} else {
					ok = ok && b&1 == 0
					t = append(t, b>>1)
				}
			}
			ji++
			if ok && !hit(t, y) {
				r = t
			}
			if y == 0 || hit(r, y-1) {
				break
			}
			y--
		}
		for i, b := range r {
			if y+i == len(rows) {
				rows = append(rows, 0)
			}
			rows[y+i] |= b
		}
	}
	height := func(n int) int {
		rows, ji = nil, 0
		for i := 0; i < n; i++ {
			drop(i)
		}
		return len(rows)
	}
	kit.P1(height(2022))

	// find a repeat of (rock kind, jet index, top rows), then extrapolate
	rows, ji = nil, 0
	const total = 1_000_000_000_000
	type key struct {
		R, J int
		Top  string
	}
	type at struct{ n, h int }
	seen := map[key]at{}
	for n := 0; n < total; n++ {
		if len(rows) > 40 {
			k := key{n % len(rocks), ji % len(jets), string(rows[len(rows)-40:])}
			if p, ok := seen[k]; ok {
				l, dh := n-p.n, len(rows)-p.h
				c := (total - n) / l
				rem := (total - n) % l
				for i := 0; i < rem; i++ {
					drop(n + i)
				}
				kit.P2(len(rows) + c*dh)
				return
			}
			seen[k] = at{n, len(rows)}
		}
		drop(n)
	}
	kit.P2(len(rows))
}
