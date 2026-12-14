package main

import "aymanhs/aocgo/kit"

// one axis: positions and velocities of the 4 moons
type axis struct{ P, V [4]int }

func (a axis) step() axis {
	for i := range a.P {
		for j := range a.P {
			a.V[i] += sign(a.P[j] - a.P[i])
		}
	}
	for i := range a.P {
		a.P[i] += a.V[i]
	}
	return a
}

func sign(n int) int { return min(1, max(-1, n)) }

func main() {
	kit.Init()
	defer kit.Done()

	var ax [3]axis
	for i, l := range kit.IntLines() {
		for k := 0; k < 3; k++ {
			ax[k].P[i] = l[k]
		}
	}
	cur := ax
	for s := 0; s < 1000; s++ {
		for k := range cur {
			cur[k] = cur[k].step()
		}
	}
	total := 0
	for i := 0; i < 4; i++ {
		pot, kin := 0, 0
		for k := range cur {
			pot += kit.Abs(cur[k].P[i])
			kin += kit.Abs(cur[k].V[i])
		}
		total += pot * kin
	}
	kit.P1(total)

	// the system is reversible, so each axis returns to its start: mu == 0
	l := 1
	for _, a := range ax {
		_, lam := kit.Cycle(a, axis.step)
		l = kit.LCM(l, lam)
	}
	kit.P2(l)
}
