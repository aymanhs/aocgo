package kit

import "container/heap"

type Edge[S comparable] struct {
	To   S
	Cost int
}

// Reach is BFS from starts; it returns each reachable state's step count.
// maxDepth < 0 means unlimited.
func Reach[S comparable](starts []S, next func(S) []S, maxDepth int) map[S]int {
	dist := make(map[S]int, len(starts))
	q := append([]S(nil), starts...)
	for _, s := range starts {
		dist[s] = 0
	}
	for len(q) > 0 {
		s := q[0]
		q = q[1:]
		d := dist[s]
		if maxDepth >= 0 && d >= maxDepth {
			continue
		}
		for _, n := range next(s) {
			if _, seen := dist[n]; !seen {
				dist[n] = d + 1
				q = append(q, n)
			}
		}
	}
	return dist
}

// Path returns the shortest [start..goal] by steps, or nil.
func Path[S comparable](starts []S, next func(S) []S, goal func(S) bool) []S {
	prev := map[S]S{}
	seen := map[S]bool{}
	q := append([]S(nil), starts...)
	for _, s := range starts {
		seen[s] = true
	}
	for len(q) > 0 {
		s := q[0]
		q = q[1:]
		if goal(s) {
			p := []S{s}
			for _, ok := prev[s]; ok; _, ok = prev[s] {
				s = prev[s]
				p = append([]S{s}, p...)
			}
			return p
		}
		for _, n := range next(s) {
			if !seen[n] {
				seen[n] = true
				prev[n] = s
				q = append(q, n)
			}
		}
	}
	return nil
}

type item[S comparable] struct {
	s    S
	cost int
}
type pq[S comparable] []item[S]

func (h pq[S]) Len() int           { return len(h) }
func (h pq[S]) Less(i, j int) bool { return h[i].cost < h[j].cost }
func (h pq[S]) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *pq[S]) Push(x any)        { *h = append(*h, x.(item[S])) }
func (h *pq[S]) Pop() any {
	o := *h
	x := o[len(o)-1]
	*h = o[:len(o)-1]
	return x
}

// Dijkstra settles states in cost order and stops at the first state satisfying goal
// (goal may be nil to settle everything). It returns the settled costs and, if goal
// was reached, that state with ok=true.
func Dijkstra[S comparable](starts []S, next func(S) []Edge[S], goal func(S) bool) (dist map[S]int, last S, ok bool) {
	dist = map[S]int{}
	best := map[S]int{}
	h := &pq[S]{}
	for _, s := range starts {
		best[s] = 0
		heap.Push(h, item[S]{s, 0})
	}
	for h.Len() > 0 {
		it := heap.Pop(h).(item[S])
		if _, done := dist[it.s]; done {
			continue
		}
		dist[it.s] = it.cost
		if goal != nil && goal(it.s) {
			return dist, it.s, true
		}
		for _, e := range next(it.s) {
			c := it.cost + e.Cost
			if b, seen := best[e.To]; !seen || c < b {
				best[e.To] = c
				heap.Push(h, item[S]{e.To, c})
			}
		}
	}
	return dist, last, false
}
