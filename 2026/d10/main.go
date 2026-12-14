package main

import (
	"sort"

	"aymanhs/aocgo/kit"
)

const maxRobots = 12

// state: robot cells (index y*W+x), -1 = unused
type state [maxRobots]int16

func main() {
	kit.Init()
	defer kit.Done()

	p1, p2 := 1, 1
	for _, sec := range kit.Sections() {
		g := kit.ParseGrid(joinLines(sec), func(r rune) rune { return r })
		robots := g.FindAll(kit.Is('@'))
		shelters := g.FindAll(kit.Is('S'))
		n := len(robots)
		open := func(r rune) bool { return r != '#' }

		// alone: cheapest way to pair every robot with its own shelter (bitmask DP)
		var d [maxRobots][maxRobots]int
		for i, r := range robots {
			dist := g.Reach(r, open, -1)
			for j, s := range shelters {
				d[i][j] = 1 << 40 // unreachable
				if v, ok := dist[s]; ok {
					d[i][j] = v
				}
			}
		}
		best := map[int]int{0: 0}
		for i := 0; i < n; i++ {
			next := map[int]int{}
			for mask, c := range best {
				for j := range shelters {
					if mask>>j&1 == 0 {
						m := mask | 1<<j
						if v, ok := next[m]; !ok || c+d[i][j] < v {
							next[m] = c + d[i][j]
						}
					}
				}
			}
			best = next
		}
		min1 := 1 << 60
		for _, c := range best {
			min1 = min(min1, c)
		}
		p1 *= min1

		// broadcast: one instruction moves every robot that can move; a robot is stuck
		// by a crystal or by a stuck robot in front of it
		var start state
		for i := range start {
			start[i] = -1
		}
		for i, r := range robots {
			start[i] = int16(r.Y*g.W + r.X)
		}
		pt := func(c int16) kit.Point { return kit.Point{X: int(c) % g.W, Y: int(c) / g.W} }
		next := func(s state) []state {
			var out []state
			for _, dir := range kit.Dirs4 {
				var stuck [maxRobots]bool
				occupied := map[kit.Point]int{}
				for i := 0; i < n; i++ {
					occupied[pt(s[i])] = i
				}
				for changed := true; changed; {
					changed = false
					for i := 0; i < n; i++ {
						if stuck[i] {
							continue
						}
						t := pt(s[i]).Add(dir)
						j, hit := occupied[t]
						if !g.In(t) || g.At(t) == '#' || (hit && stuck[j]) {
							stuck[i], changed = true, true
						}
					}
				}
				t := s
				for i := 0; i < n; i++ {
					if !stuck[i] {
						q := pt(s[i]).Add(dir)
						t[i] = int16(q.Y*g.W + q.X)
					}
				}
				if t != s {
					out = append(out, t)
				}
			}
			return out
		}
		goal := func(s state) bool {
			for i := 0; i < n; i++ {
				if g.At(pt(s[i])) != 'S' {
					return false
				}
			}
			return true
		}
		// robots in rooms that never touch cannot interact: each is a tiny automaton, so
		// a joint state is one small number per robot and a move is a table lookup
		if steps, ok := isolated(g, robots, open); ok {
			p2 *= steps
			continue
		}
		path := kit.Path([]state{start}, next, goal)
		if path == nil {
			panic("no broadcast solution")
		}
		p2 *= len(path) - 1
	}
	kit.P1(p1)
	kit.P2(p2)
}

func joinLines(l []string) string {
	s := ""
	for _, x := range l {
		s += x + "\n"
	}
	return s
}

// isolated solves broadcast mode when every robot has a room of its own (no shared cells,
// at most 256 cells each); ok is false if the rooms overlap
func isolated(g *kit.Grid[rune], robots []kit.Point, open func(rune) bool) (steps int, ok bool) {
	n := len(robots)
	if n > maxRobots {
		return 0, false
	}
	owner := map[kit.Point]int{}
	local := make([]map[kit.Point]int, n)
	var cells [][]kit.Point
	for i, r := range robots {
		local[i] = map[kit.Point]int{}
		var cs []kit.Point
		for p := range g.Reach(r, open, -1) {
			if _, taken := owner[p]; taken {
				return 0, false
			}
			owner[p] = i
			cs = append(cs, p)
		}
		if len(cs) > 256 {
			return 0, false
		}
		sort.Slice(cs, func(a, b int) bool { return cs[a].Y*g.W+cs[a].X < cs[b].Y*g.W+cs[b].X })
		for k, p := range cs {
			local[i][p] = k
		}
		cells = append(cells, cs)
	}
	// mv[i][dir][k]: where robot i's cell k ends up after an instruction
	mv := make([][4][]uint8, n)
	for i := range mv {
		for d, dir := range kit.Dirs4 {
			mv[i][d] = make([]uint8, len(cells[i]))
			for k, p := range cells[i] {
				q := p.Add(dir)
				if j, in := local[i][q]; in {
					mv[i][d][k] = uint8(j)
				} else {
					mv[i][d][k] = uint8(k)
				}
			}
		}
	}
	type key [maxRobots]uint8
	var start key
	for i, r := range robots {
		start[i] = uint8(local[i][r])
	}
	done := func(k key) bool {
		for i := 0; i < n; i++ {
			if g.At(cells[i][k[i]]) != 'S' {
				return false
			}
		}
		return true
	}
	// distance from each cell to the nearest shelter of its room; the farthest robot
	// bounds the instructions still needed (one instruction moves a robot one step)
	toShelter := make([][]int, n)
	for i := range robots {
		var shelters []kit.Point
		for _, p := range cells[i] {
			if g.At(p) == 'S' {
				shelters = append(shelters, p)
			}
		}
		d := kit.Reach(shelters, func(p kit.Point) []kit.Point {
			var out []kit.Point
			for _, q := range g.Neighbors(p, kit.Dirs4) {
				if open(g.At(q)) {
					out = append(out, q)
				}
			}
			return out
		}, -1)
		toShelter[i] = make([]int, len(cells[i]))
		for k, p := range cells[i] {
			v, ok := d[p]
			if !ok {
				return 0, false
			}
			toShelter[i][k] = v
		}
	}
	h := func(k key) int {
		m := 0
		for i := 0; i < n; i++ {
			m = max(m, toShelter[i][k[i]])
		}
		return m
	}
	next := func(k key) []kit.Edge[key] {
		var out []kit.Edge[key]
		for d := 0; d < 4; d++ {
			t := k
			for i := 0; i < n; i++ {
				t[i] = mv[i][d][k[i]]
			}
			if t != k {
				out = append(out, kit.Edge[key]{To: t, Cost: 1})
			}
		}
		return out
	}
	dist, last, found := kit.AStar([]key{start}, next, done, h)
	if !found {
		panic("no broadcast solution")
	}
	return dist[last], true
}
