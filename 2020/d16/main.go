package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

type rule struct {
	name string
	r    [2]kit.Span
}

func (r rule) ok(v int) bool { return r.r[0].Has(v) || r.r[1].Has(v) }

func main() {
	kit.Init()
	defer kit.Done()

	sec := kit.Sections()
	var rules []rule
	for _, l := range sec[0] {
		name, rest, _ := strings.Cut(l, ": ")
		var r [2]kit.Span
		kit.Scan(rest, "%d-%d or %d-%d", &r[0].Lo, &r[0].Hi, &r[1].Lo, &r[1].Hi)
		rules = append(rules, rule{name, r})
	}
	mine := kit.Ints(sec[1][1])
	anyOK := func(v int) bool {
		for _, r := range rules {
			if r.ok(v) {
				return true
			}
		}
		return false
	}
	var valid [][]int
	bad := 0
	for _, l := range sec[2][1:] {
		t := kit.Ints(l)
		good := true
		for _, v := range t {
			if !anyOK(v) {
				bad += v
				good = false
			}
		}
		if good {
			valid = append(valid, t)
		}
	}
	kit.P1(bad)

	// cand[f] = rules that every valid ticket satisfies at field f
	n := len(rules)
	cand := make([]map[int]bool, n)
	for f := range cand {
		cand[f] = map[int]bool{}
		for ri, r := range rules {
			all := true
			for _, t := range valid {
				all = all && r.ok(t[f])
			}
			if all {
				cand[f][ri] = true
			}
		}
	}
	// repeatedly fix the field that has a single candidate
	assign := make([]int, n)
	for done := 0; done < n; done++ {
		for f := range cand {
			if len(cand[f]) == 1 {
				for ri := range cand[f] {
					assign[f] = ri
					for g := range cand {
						delete(cand[g], ri)
					}
				}
				break
			}
		}
	}
	p := 1
	for f, ri := range assign {
		if strings.HasPrefix(rules[ri].name, "departure") {
			p *= mine[f]
		}
	}
	kit.P2(p)
}
