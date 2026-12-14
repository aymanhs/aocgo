package main

import "aymanhs/aocgo/kit"

// hall: 11 cells; rooms: 4 columns (hall x = 2,4,6,8), index 0 = top. 0 = empty, 1..4 = A..D
type state struct {
	Hall  [11]int8
	Room  [4][4]int8
	Depth int
}

var roomX = [4]int{2, 4, 6, 8}

func (s state) clear(a, b int) bool { // hall cells strictly after a up to and including b
	step := 1
	if b < a {
		step = -1
	}
	for x := a + step; x != b+step; x += step {
		if s.Hall[x] != 0 {
			return false
		}
	}
	return true
}

func next(s state) []kit.Edge[state] {
	var out []kit.Edge[state]
	// hall -> room
	for x, a := range s.Hall {
		if a == 0 {
			continue
		}
		r := int(a) - 1
		if !s.clear(x, roomX[r]) {
			continue
		}
		deep := -1
		ok := true
		for d := 0; d < s.Depth; d++ {
			switch s.Room[r][d] {
			case 0:
				deep = d
			case a:
			default:
				ok = false
			}
		}
		if !ok || deep < 0 {
			continue
		}
		t := s
		t.Hall[x] = 0
		t.Room[r][deep] = a
		steps := kit.Abs(x-roomX[r]) + deep + 1
		out = append(out, kit.Edge[state]{To: t, Cost: steps * pow10(int(a)-1)})
	}
	// room -> hall
	for r := 0; r < 4; r++ {
		top := -1
		for d := 0; d < s.Depth; d++ {
			if s.Room[r][d] != 0 {
				top = d
				break
			}
		}
		if top < 0 {
			continue
		}
		settled := true
		for d := top; d < s.Depth; d++ {
			if int(s.Room[r][d]) != r+1 {
				settled = false
			}
		}
		if settled {
			continue
		}
		a := s.Room[r][top]
		for x := 0; x < 11; x++ {
			if x == 2 || x == 4 || x == 6 || x == 8 || s.Hall[x] != 0 || !s.clear(roomX[r], x) {
				continue
			}
			t := s
			t.Room[r][top] = 0
			t.Hall[x] = a
			steps := kit.Abs(x-roomX[r]) + top + 1
			out = append(out, kit.Edge[state]{To: t, Cost: steps * pow10(int(a)-1)})
		}
	}
	return out
}

func pow10(n int) int {
	v := 1
	for ; n > 0; n-- {
		v *= 10
	}
	return v
}

func main() {
	kit.Init()
	defer kit.Done()

	l := kit.Lines()
	row := func(s string) [4]int8 {
		var o [4]int8
		for i := range o {
			o[i] = int8(s[3+2*i] - 'A' + 1)
		}
		return o
	}
	solve := func(rows ...[4]int8) int {
		s := state{Depth: len(rows)}
		for d, r := range rows {
			for i := 0; i < 4; i++ {
				s.Room[i][d] = r[i]
			}
		}
		var goal state
		goal.Depth = s.Depth
		for i := 0; i < 4; i++ {
			for d := 0; d < s.Depth; d++ {
				goal.Room[i][d] = int8(i + 1)
			}
		}
		dist, _, ok := kit.Dijkstra([]state{s}, next, func(t state) bool { return t == goal })
		if !ok {
			panic("no solution")
		}
		return dist[goal]
	}
	a, b := row(l[2]), row(l[3])
	kit.P1(solve(a, b))
	kit.P2(solve(a, row("  #D#C#B#A#"), row("  #D#B#A#C#"), b))
}
