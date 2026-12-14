package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	parent := map[string]string{}
	adj := map[string][]string{}
	for _, l := range kit.Lines() {
		a, b, _ := strings.Cut(l, ")")
		parent[b] = a
		adj[a] = append(adj[a], b)
		adj[b] = append(adj[b], a)
	}
	depth := kit.Memo(func(self func(string) int, n string) int {
		if n == "COM" {
			return 0
		}
		return 1 + self(parent[n])
	})
	t := 0
	for n := range parent {
		t += depth(n)
	}
	kit.P1(t)
	kit.P2(kit.Reach([]string{"YOU"}, func(n string) []string { return adj[n] }, -1)["SAN"] - 2)
}
