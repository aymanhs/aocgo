package main

import (
	"strconv"
	"strings"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	rules := map[string][]string{} // wire -> tokens of its expression
	for _, l := range kit.Lines() {
		e, w, _ := strings.Cut(l, " -> ")
		rules[w] = strings.Fields(e)
	}
	solve := func() uint16 {
		var wire func(string) uint16
		wire = kit.Memo(func(self func(string) uint16, w string) uint16 {
			if n, err := strconv.Atoi(w); err == nil {
				return uint16(n)
			}
			t := rules[w]
			switch len(t) {
			case 1:
				return self(t[0])
			case 2:
				return ^self(t[1])
			}
			a, b := self(t[0]), self(t[2])
			switch t[1] {
			case "AND":
				return a & b
			case "OR":
				return a | b
			case "LSHIFT":
				return a << b
			default:
				return a >> b
			}
		})
		return wire("a")
	}
	a := solve()
	kit.P1(a)
	rules["b"] = []string{strconv.Itoa(int(a))}
	kit.P2(solve())
}
