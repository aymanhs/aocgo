package main

import (
	"strconv"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	lines := kit.Lines()
	w := len(lines[0])
	// most common bit at position i among rows (1 on ties)
	common := func(rows []string, i int) byte {
		ones := 0
		for _, r := range rows {
			if r[i] == '1' {
				ones++
			}
		}
		if 2*ones >= len(rows) {
			return '1'
		}
		return '0'
	}
	var g, e []byte
	for i := 0; i < w; i++ {
		c := common(lines, i)
		g = append(g, c)
		e = append(e, '1'+'0'-c)
	}
	num := func(s string) int { v, _ := strconv.ParseInt(s, 2, 0); return int(v) }
	kit.P1(num(string(g)) * num(string(e)))

	rating := func(keepCommon bool) int {
		rows := lines
		for i := 0; len(rows) > 1; i++ {
			c := common(rows, i)
			var keep []string
			for _, r := range rows {
				if (r[i] == c) == keepCommon {
					keep = append(keep, r)
				}
			}
			rows = keep
		}
		return num(rows[0])
	}
	kit.P2(rating(true) * rating(false))
}
