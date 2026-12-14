package main

import "aymanhs/aocgo/kit"

type state struct {
	P kit.Point
	L int
}

func main() {
	kit.Init()
	defer kit.Done()

	lines := kit.Lines()
	h, w := len(lines), 0
	for _, l := range lines {
		w = max(w, len(l))
	}
	at := func(p kit.Point) byte {
		if p.Y < 0 || p.Y >= h || p.X < 0 || p.X >= len(lines[p.Y]) {
			return ' '
		}
		return lines[p.Y][p.X]
	}
	isLetter := func(c byte) bool { return c >= 'A' && c <= 'Z' }
	// a portal label sits right next to the '.' it belongs to, read left-to-right / top-to-bottom
	ends := map[string][]kit.Point{}
	label := map[kit.Point]string{}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			p := kit.Point{X: x, Y: y}
			if at(p) != '.' {
				continue
			}
			for _, d := range kit.Dirs4 {
				a, b := p.Add(d), p.Add(kit.Point{X: 2 * d.X, Y: 2 * d.Y})
				if isLetter(at(a)) && isLetter(at(b)) {
					l := string([]byte{at(a), at(b)})
					if d.X < 0 || d.Y < 0 {
						l = string([]byte{at(b), at(a)})
					}
					ends[l] = append(ends[l], p)
					label[p] = l
				}
			}
		}
	}
	outer := func(p kit.Point) bool { return p.X == 2 || p.Y == 2 || p.X == w-3 || p.Y == h-3 }
	solve := func(recursive bool) int {
		next := func(s state) []state {
			var out []state
			for _, q := range s.P.Neighbors4() {
				if at(q) == '.' {
					out = append(out, state{q, s.L})
				}
			}
			if l, ok := label[s.P]; ok && l != "AA" && l != "ZZ" {
				to := ends[l][0]
				if to == s.P {
					to = ends[l][1]
				}
				dl := 0
				if recursive {
					dl = 1
					if outer(s.P) {
						dl = -1
					}
				}
				if s.L+dl >= 0 && s.L+dl <= len(ends) {
					out = append(out, state{to, s.L + dl})
				}
			}
			return out
		}
		start, end := state{P: ends["AA"][0]}, state{P: ends["ZZ"][0]}
		p := kit.Path([]state{start}, next, func(s state) bool { return s == end })
		return len(p) - 1
	}
	kit.P1(solve(false))
	kit.P2(solve(true))
}
