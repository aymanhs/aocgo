package main

import (
	"strconv"

	"aymanhs/aocgo/kit"
)

type key struct{ stone, blinks int }

func main() {
	kit.Init()
	defer kit.Done()

	count := kit.Memo(func(self func(key) int, k key) int {
		if k.blinks == 0 {
			return 1
		}
		if k.stone == 0 {
			return self(key{1, k.blinks - 1})
		}
		if s := strconv.Itoa(k.stone); len(s)%2 == 0 {
			a, _ := strconv.Atoi(s[:len(s)/2])
			b, _ := strconv.Atoi(s[len(s)/2:])
			return self(key{a, k.blinks - 1}) + self(key{b, k.blinks - 1})
		}
		return self(key{k.stone * 2024, k.blinks - 1})
	})
	total := func(blinks int) int {
		t := 0
		for _, s := range kit.Ints(kit.Input()) {
			t += count(key{s, blinks})
		}
		return t
	}
	kit.P1(total(25))
	kit.P2(total(75))
}
