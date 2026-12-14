package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

type content struct {
	n    int
	name string
}

func main() {
	kit.Init()
	defer kit.Done()

	rules := map[string][]content{}
	for _, l := range kit.Lines() {
		outer, rest, _ := strings.Cut(l, " bags contain ")
		for _, c := range strings.Split(strings.TrimSuffix(rest, "."), ", ") {
			if c == "no other bags" {
				continue
			}
			f := strings.Fields(c)
			rules[outer] = append(rules[outer], content{kit.Ints(f[0])[0], f[1] + " " + f[2]})
		}
	}
	holds := kit.Memo(func(self func(string) bool, b string) bool {
		for _, c := range rules[b] {
			if c.name == "shiny gold" || self(c.name) {
				return true
			}
		}
		return false
	})
	n := 0
	for b := range rules {
		if holds(b) {
			n++
		}
	}
	kit.P1(n)
	inside := kit.Memo(func(self func(string) int, b string) int {
		t := 0
		for _, c := range rules[b] {
			t += c.n * (1 + self(c.name))
		}
		return t
	})
	kit.P2(inside("shiny gold"))
}
