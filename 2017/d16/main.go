package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	moves := strings.Split(kit.Input(), ",")
	dance := func(s string) string {
		p := []byte(s)
		for _, m := range moves {
			a := strings.Split(m[1:], "/")
			switch m[0] {
			case 's':
				n := kit.Ints(a[0])[0]
				p = append(append([]byte{}, p[len(p)-n:]...), p[:len(p)-n]...)
			case 'x':
				i, j := kit.Ints(a[0])[0], kit.Ints(a[1])[0]
				p[i], p[j] = p[j], p[i]
			case 'p':
				i, j := strings.IndexByte(string(p), a[0][0]), strings.IndexByte(string(p), a[1][0])
				p[i], p[j] = p[j], p[i]
			}
		}
		return string(p)
	}
	start := "abcdefghijklmnop"
	kit.P1(dance(start))
	kit.P2(kit.Iterate(start, dance, 1_000_000_000))
}
