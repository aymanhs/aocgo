package main

import (
	"fmt"
	"math"
	"strings"

	"aymanhs/aocgo/kit"
)

// Locations repeat (a name may be defined several times, and X is only ever named as a
// reference), so every line is a linear equation over the coordinates and the whole
// system is solved with Gauss-Jordan elimination: x and y ride along as two right-hand sides.
func main() {
	kit.Init()
	defer kit.Done()

	idx := map[string]int{}
	id := func(name string) int {
		if _, ok := idx[name]; !ok {
			idx[name] = len(idx)
		}
		return idx[name]
	}
	type eq struct {
		coef map[int]float64
		rhs  [2]float64
	}
	var eqs []eq
	for _, l := range kit.Lines() {
		name, def, _ := strings.Cut(l, " is ")
		f := strings.Fields(def)
		v := kit.Ints(def)
		e := eq{coef: map[int]float64{}}
		switch f[0] {
		case "at":
			e.coef[id(name)] = 1
			e.rhs = [2]float64{float64(v[0]), float64(v[1])}
		case "between":
			e.coef[id(name)] += 2
			e.coef[id(f[1])] -= 1
			e.coef[id(f[3])] -= 1
		default: // name = from + (dx, dy)
			e.coef[id(name)] += 1
			e.coef[id(f[len(f)-1])] -= 1
			e.rhs = [2]float64{float64(v[0]), float64(v[1])}
		}
		eqs = append(eqs, e)
	}
	n := len(idx)
	m := make([][]float64, len(eqs))
	for i, e := range eqs {
		m[i] = make([]float64, n+2)
		for c, k := range e.coef {
			m[i][c] = k
		}
		m[i][n], m[i][n+1] = e.rhs[0], e.rhs[1]
	}
	pivotRow := make([]int, n)
	row := 0
	for c := 0; c < n; c++ {
		pivotRow[c] = -1
		best := row
		for r := row; r < len(m); r++ {
			if math.Abs(m[r][c]) > math.Abs(m[best][c]) {
				best = r
			}
		}
		if row == len(m) || math.Abs(m[best][c]) < 1e-9 {
			continue
		}
		m[row], m[best] = m[best], m[row]
		p := m[row][c]
		for k := c; k < n+2; k++ {
			m[row][k] /= p
		}
		for r := range m {
			if f := m[r][c]; r != row && f != 0 {
				for k := c; k < n+2; k++ {
					m[r][k] -= f * m[row][k]
				}
			}
		}
		pivotRow[c] = row
		row++
	}
	find := func(name string) string {
		c := idx[name]
		r := pivotRow[c]
		if r < 0 {
			panic(name + " is undetermined")
		}
		for k := 0; k < n; k++ {
			if k != c && math.Abs(m[r][k]) > 1e-9 {
				panic(name + " depends on a free location")
			}
		}
		return fmt.Sprintf("%d,%d", int(math.Round(m[r][n])), int(math.Round(m[r][n+1])))
	}
	kit.P1(find("SHOVEL"))
	kit.P2(find("X"))
}
