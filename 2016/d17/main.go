package main

import (
	"crypto/md5"
	"encoding/hex"

	"aymanhs/aocgo/kit"
)

type state struct {
	P    kit.Point
	Path string
}

func main() {
	kit.Init()
	defer kit.Done()

	pass := kit.Input()
	vault := kit.Point{X: 3, Y: 3}
	// door order in the hash: up, down, left, right
	moves := []struct {
		c byte
		d kit.Point
	}{{'U', kit.Point{Y: -1}}, {'D', kit.Point{Y: 1}}, {'L', kit.Point{X: -1}}, {'R', kit.Point{X: 1}}}
	next := func(s state) []state {
		if s.P == vault {
			return nil
		}
		h := md5.Sum([]byte(pass + s.Path))
		hex := hex.EncodeToString(h[:2])
		var out []state
		for i, m := range moves {
			q := s.P.Add(m.d)
			if hex[i] >= 'b' && q.X >= 0 && q.Y >= 0 && q.X < 4 && q.Y < 4 {
				out = append(out, state{q, s.Path + string(m.c)})
			}
		}
		return out
	}
	start := []state{{}}
	p := kit.Path(start, next, func(s state) bool { return s.P == vault })
	kit.P1(p[len(p)-1].Path)
	longest := 0
	for s, d := range kit.Reach(start, next, -1) {
		if s.P == vault {
			longest = max(longest, d)
		}
	}
	kit.P2(longest)
}
