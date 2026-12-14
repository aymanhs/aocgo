package main

import (
	"sort"
	"strings"

	"aymanhs/aocgo/kit"
)

type hand struct {
	cards string
	bid   int
}

func main() {
	kit.Init()
	defer kit.Done()

	var hands []hand
	for _, f := range kit.Fields() {
		hands = append(hands, hand{f[0], kit.Ints(f[1])[0]})
	}
	// type = counts sorted descending, jokers (if wild) added to the biggest group
	strength := func(h string, order string, wild bool) []int {
		counts := map[rune]int{}
		jokers := 0
		for _, c := range h {
			if wild && c == 'J' {
				jokers++
			} else {
				counts[c]++
			}
		}
		var cs []int
		for _, n := range counts {
			cs = append(cs, n)
		}
		sort.Sort(sort.Reverse(sort.IntSlice(cs)))
		if len(cs) == 0 {
			cs = []int{0}
		}
		cs[0] += jokers
		key := append([]int(nil), cs...)
		key = append(key, 0, 0, 0, 0, 0)[:5]
		for _, c := range h {
			key = append(key, strings.IndexRune(order, c))
		}
		return key
	}
	winnings := func(order string, wild bool) int {
		key := map[string][]int{}
		for _, h := range hands {
			key[h.cards] = strength(h.cards, order, wild)
		}
		sort.Slice(hands, func(i, j int) bool {
			a, b := key[hands[i].cards], key[hands[j].cards]
			for k := range a {
				if a[k] != b[k] {
					return a[k] < b[k]
				}
			}
			return false
		})
		t := 0
		for i, h := range hands {
			t += (i + 1) * h.bid
		}
		return t
	}
	kit.P1(winnings("23456789TJQKA", false))
	kit.P2(winnings("J23456789TQKA", true))
}
