package main

import "aymanhs/aocgo/kit"

func main() {
	kit.Init()
	defer kit.Done()

	lines := kit.Lines()
	at := func(p kit.Point) byte {
		if p.Y < 0 || p.Y >= len(lines) || p.X < 0 || p.X >= len(lines[p.Y]) {
			return ' '
		}
		return lines[p.Y][p.X]
	}
	p := kit.Point{}
	for at(p) != '|' {
		p.X++
	}
	d := kit.Point{Y: 1}
	var letters []byte
	steps := 0
	for at(p) != ' ' {
		switch c := at(p); {
		case c == '+':
			// turn onto whichever side continues the line
			for _, nd := range []kit.Point{{X: d.Y, Y: d.X}, {X: -d.Y, Y: -d.X}} {
				if at(p.Add(nd)) != ' ' {
					d = nd
					break
				}
			}
		case c >= 'A' && c <= 'Z':
			letters = append(letters, c)
		}
		p = p.Add(d)
		steps++
	}
	kit.P1(string(letters))
	kit.P2(steps)
}
