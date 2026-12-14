package main

import (
	"sort"
	"strings"

	"aymanhs/aocgo/kit"
)

func main() {
	kit.Init()
	defer kit.Done()

	adj := map[string]map[string]bool{}
	link := func(a, b string) {
		if adj[a] == nil {
			adj[a] = map[string]bool{}
		}
		adj[a][b] = true
	}
	for _, l := range kit.Lines() {
		a, b, _ := strings.Cut(l, "-")
		link(a, b)
		link(b, a)
	}
	tri := map[[3]string]bool{}
	for a := range adj {
		for b := range adj[a] {
			for c := range adj[b] {
				if adj[a][c] && (a[0] == 't' || b[0] == 't' || c[0] == 't') {
					t := []string{a, b, c}
					sort.Strings(t)
					tri[[3]string{t[0], t[1], t[2]}] = true
				}
			}
		}
	}
	kit.P1(len(tri))

	// Bron-Kerbosch with pivoting: the largest clique
	var best []string
	var bk func(r, p, x map[string]bool)
	bk = func(r, p, x map[string]bool) {
		if len(p) == 0 && len(x) == 0 {
			if len(r) > len(best) {
				best = best[:0]
				for n := range r {
					best = append(best, n)
				}
			}
			return
		}
		var pivot string
		for u := range p {
			pivot = u
			break
		}
		for u := range x {
			pivot = u
			break
		}
		for v := range p {
			if adj[pivot][v] {
				continue
			}
			nr, np, nx := map[string]bool{v: true}, map[string]bool{}, map[string]bool{}
			for k := range r {
				nr[k] = true
			}
			for k := range p {
				if adj[v][k] {
					np[k] = true
				}
			}
			for k := range x {
				if adj[v][k] {
					nx[k] = true
				}
			}
			bk(nr, np, nx)
			delete(p, v)
			x[v] = true
		}
	}
	all := map[string]bool{}
	for n := range adj {
		all[n] = true
	}
	bk(map[string]bool{}, all, map[string]bool{})
	sort.Strings(best)
	kit.P2(strings.Join(best, ","))
}
