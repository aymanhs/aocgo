package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

// ports of a room, in this order: left, right, up, down (the middle cell of each side)
const (
	pL = iota
	pR
	pU
	pD
)

// dist[a][b]: fewest steps from port a's cell to port b's cell inside the room; -1 = none
type table [4][4]int

type room struct{ tpl, mun []string }

type node struct{ R, C, P int }

func main() {
	kit.Init()
	defer kit.Done()

	var lines []string
	for _, l := range kit.Lines() {
		if l != "" {
			lines = append(lines, l)
		}
	}
	n := len(lines[1])
	mid := n / 2
	rooms := map[byte]room{}
	for i := 0; i < len(lines); i += 1 + 2*n {
		rooms[lines[i][6]] = room{lines[i+1 : i+1+n], lines[i+1+n : i+1+2*n]}
	}
	ports := [4]kit.Point{{X: 0, Y: mid}, {X: n - 1, Y: mid}, {X: mid, Y: 0}, {X: mid, Y: n - 1}}

	// level 0: a mundane room is a small maze
	leaf := map[byte]table{}
	for name, r := range rooms {
		g := kit.ParseGrid(strings.Join(r.mun, "\n"), func(c rune) rune { return c })
		var t table
		for a, pa := range ports {
			d := g.Reach(pa, func(c rune) bool { return c == '.' }, -1)
			for b, pb := range ports {
				t[a][b] = -1
				if v, ok := d[pb]; ok {
					t[a][b] = v
				}
			}
		}
		leaf[name] = t
	}

	// one expansion up: a room is an n*n block of children, each a table of its own;
	// Dijkstra over the children's port cells, where neighbouring ports touch at cost 1
	build := func(r room, child map[byte]table) table {
		touch := map[int]int{pL: pR, pR: pL, pU: pD, pD: pU}
		step := [4]kit.Point{{X: -1}, {X: 1}, {Y: -1}, {Y: 1}}
		next := func(u node) []kit.Edge[node] {
			var out []kit.Edge[node]
			tab := child[r.tpl[u.R][u.C]]
			for q := 0; q < 4; q++ {
				if q != u.P && tab[u.P][q] >= 0 {
					out = append(out, kit.Edge[node]{To: node{u.R, u.C, q}, Cost: tab[u.P][q]})
				}
			}
			if nb := (kit.Point{X: u.C + step[u.P].X, Y: u.R + step[u.P].Y}); nb.X >= 0 && nb.X < n && nb.Y >= 0 && nb.Y < n {
				out = append(out, kit.Edge[node]{To: node{nb.Y, nb.X, touch[u.P]}, Cost: 1})
			}
			return out
		}
		// the block's own ports are the matching ports of the children on its edge
		outer := [4]node{{mid, 0, pL}, {mid, n - 1, pR}, {0, mid, pU}, {n - 1, mid, pD}}
		var t table
		for a, s := range outer {
			dist, _, _ := kit.Dijkstra([]node{s}, next, nil)
			for b, e := range outer {
				t[a][b] = -1
				if v, ok := dist[e]; ok {
					t[a][b] = v
				}
			}
		}
		return t
	}

	// the template is the first level; eight expansions on top of it make nine builds
	tab := leaf
	for level := 0; level < 9; level++ {
		next := map[byte]table{}
		for name, r := range rooms {
			next[name] = build(r, tab)
		}
		tab = next
	}
	kit.P1(tab['T'][pL][pR])
}
