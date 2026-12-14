package main

import (
	"strings"

	"aymanhs/aocgo/kit"
)

type ins struct {
	op  string
	arg int
}

func main() {
	kit.Init()
	defer kit.Done()

	var prog []ins
	for _, l := range kit.Lines() {
		f := strings.Fields(l)
		prog = append(prog, ins{f[0], kit.Ints(f[1])[0]})
	}
	// returns the accumulator and whether the program ran off its end (vs. looping)
	run := func(flip int) (int, bool) {
		seen := make([]bool, len(prog))
		acc := 0
		for pc := 0; pc < len(prog); {
			if seen[pc] {
				return acc, false
			}
			seen[pc] = true
			op := prog[pc].op
			if pc == flip {
				op = map[string]string{"nop": "jmp", "jmp": "nop"}[op]
			}
			switch op {
			case "acc":
				acc += prog[pc].arg
			case "jmp":
				pc += prog[pc].arg
				continue
			}
			pc++
		}
		return acc, true
	}
	acc, _ := run(-1)
	kit.P1(acc)
	for i := range prog {
		if prog[i].op != "acc" {
			if acc, ok := run(i); ok {
				kit.P2(acc)
				return
			}
		}
	}
}
