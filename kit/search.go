package kit

import (
	"container/heap"
	"fmt"
)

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

// Walk visits states in BFS order, carrying an accumulator from each start.
// step returns false to prune an arrival; stop may be nil. The returned map
// contains the accumulators of visited states, including the stopping state.
func Walk[S comparable, A any](starts []S, next func(S) []S, init func(S) A, step func(A, S, S) (A, bool), stop func(S, A) bool) map[S]A {
	type entry struct {
		s   S
		acc A
	}
	out := map[S]A{}
	seen := map[S]bool{}
	var q []entry
	for _, s := range starts {
		if !seen[s] {
			seen[s] = true
			q = append(q, entry{s, init(s)})
		}
	}
	for i := 0; i < len(q); i++ {
		it := q[i]
		out[it.s] = it.acc
		if stop != nil && stop(it.s, it.acc) {
			break
		}
		for _, n := range next(it.s) {
			if seen[n] {
				continue
			}
			if acc, ok := step(it.acc, it.s, n); ok {
				seen[n] = true
				q = append(q, entry{n, acc})
			}
		}
	}
	return out
}

type item[S any] struct {
	s        S
	cost     int
	priority int
	seq      int
}
type pq[S any] []item[S]

func (h pq[S]) Len() int { return len(h) }
func (h pq[S]) Less(i, j int) bool {
	return h[i].priority < h[j].priority || h[i].priority == h[j].priority && h[i].seq < h[j].seq
}
func (h pq[S]) Swap(i, j int) { h[i], h[j] = h[j], h[i] }
func (h *pq[S]) Push(x any)   { *h = append(*h, x.(item[S])) }
func (h *pq[S]) Pop() any {
	o := *h
	x := o[len(o)-1]
	o[len(o)-1] = item[S]{}
	*h = o[:len(o)-1]
	return x
}

// Best visits states in increasing accumulator order, keeping the cheapest
// arrival. init must return non-negative values and step must not decrease them;
// step returns false to prune an arrival. stop may be nil.
func Best[S comparable](starts []S, next func(S) []S, init func(S) int, step func(int, S, S) (int, bool), stop func(S, int) bool) map[S]int {
	out := map[S]int{}
	best := map[S]int{}
	h := &pq[S]{}
	seq := 0
	for _, s := range starts {
		if _, seen := best[s]; seen {
			continue
		}
		c := init(s)
		if c < 0 {
			panic("kit: Best initial cost must be non-negative")
		}
		best[s] = c
		heap.Push(h, item[S]{s: s, cost: c, priority: c, seq: seq})
		seq++
	}
	for h.Len() > 0 {
		it := heap.Pop(h).(item[S])
		if _, done := out[it.s]; done {
			continue
		}
		out[it.s] = it.cost
		if stop != nil && stop(it.s, it.cost) {
			break
		}
		for _, n := range next(it.s) {
			if _, done := out[n]; done {
				continue
			}
			c, ok := step(it.cost, it.s, n)
			if !ok {
				continue
			}
			if c < it.cost {
				panic("kit: Best accumulator must not decrease")
			}
			if b, seen := best[n]; !seen || c < b {
				best[n] = c
				heap.Push(h, item[S]{s: n, cost: c, priority: c, seq: seq})
				seq++
			}
		}
	}
	return out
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
		heap.Push(h, item[S]{s: s})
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
			if e.Cost < 0 {
				panic("kit: Dijkstra edge costs must be non-negative")
			}
			if b, seen := best[e.To]; seen && (it.cost >= b || e.Cost >= b-it.cost) {
				continue
			}
			if it.cost > int(^uint(0)>>1)-e.Cost {
				panic("kit: Dijkstra cost overflows int")
			}
			c := it.cost + e.Cost
			best[e.To] = c
			heap.Push(h, item[S]{s: e.To, cost: c, priority: c})
		}
	}
	return dist, last, false
}

// DijkstraAll is Dijkstra that keeps every cheapest route. It settles states up
// to the cheapest goal cost and returns the settled costs, each state's tied
// predecessors, and every goal state at that cost (empty if unreachable).
// Feed preds and goals to Back to collect the states on any cheapest route.
func DijkstraAll[S comparable](starts []S, next func(S) []Edge[S], goal func(S) bool) (dist map[S]int, preds map[S][]S, goals []S) {
	if goal == nil {
		panic("kit: DijkstraAll requires a goal function")
	}
	dist = map[S]int{}
	preds = map[S][]S{}
	best := map[S]int{}
	h := &pq[S]{}
	for _, s := range starts {
		best[s] = 0
		heap.Push(h, item[S]{s: s})
	}
	for h.Len() > 0 {
		it := heap.Pop(h).(item[S])
		if len(goals) > 0 && it.cost > dist[goals[0]] {
			break
		}
		if _, done := dist[it.s]; done {
			continue
		}
		dist[it.s] = it.cost
		if goal(it.s) {
			goals = append(goals, it.s)
		}
		for _, e := range next(it.s) {
			if e.Cost < 0 {
				panic("kit: DijkstraAll edge costs must be non-negative")
			}
			if _, done := dist[e.To]; done {
				continue
			}
			c := it.cost + e.Cost
			b, seen := best[e.To]
			switch {
			case !seen || c < b:
				best[e.To] = c
				preds[e.To] = []S{it.s}
				heap.Push(h, item[S]{s: e.To, cost: c, priority: c})
			case c == b:
				preds[e.To] = append(preds[e.To], it.s)
			}
		}
	}
	return dist, preds, goals
}

// Back returns every state reachable from goals by following preds (goals
// included): the states lying on some cheapest route found by DijkstraAll.
func Back[S comparable](preds map[S][]S, goals []S) map[S]bool {
	seen := map[S]bool{}
	q := append([]S(nil), goals...)
	for _, s := range q {
		seen[s] = true
	}
	for len(q) > 0 {
		s := q[len(q)-1]
		q = q[:len(q)-1]
		for _, p := range preds[s] {
			if !seen[p] {
				seen[p] = true
				q = append(q, p)
			}
		}
	}
	return seen
}

func (g *Grid[T]) checkSearchStart(start Point) {
	if !g.In(start) {
		panic(fmt.Sprintf("kit: grid search start (%d,%d) outside %dx%d grid", start.X, start.Y, g.W, g.H))
	}
}

func (g *Grid[T]) searchDirs(start Point, dirs [][]Point) []Point {
	g.checkSearchStart(start)
	if len(dirs) > 1 {
		panic("kit: grid search accepts at most one directions slice")
	}
	if len(dirs) == 1 {
		return dirs[0]
	}
	return Dirs4
}

func (g *Grid[T]) searchNext(dirs []Point, passable func(T) bool) func(Point) []Point {
	return func(p Point) []Point {
		var out []Point
		for _, q := range g.Neighbors(p, dirs) {
			if passable == nil || passable(g.At(q)) {
				out = append(out, q)
			}
		}
		return out
	}
}

// Reach returns step counts from start over passable cells. The start itself
// is not tested. A nil passable function permits every cell; maxDepth < 0
// means unlimited. Directions default to Dirs4.
func (g *Grid[T]) Reach(start Point, passable func(T) bool, maxDepth int, dirs ...[]Point) map[Point]int {
	return Reach([]Point{start}, g.searchNext(g.searchDirs(start, dirs), passable), maxDepth)
}

// ReachWith is Reach with a caller-provided neighbor function. The callback
// controls all movement, including whether points outside the grid are allowed.
func (g *Grid[T]) ReachWith(start Point, next func(Point) []Point, maxDepth int) map[Point]int {
	g.checkSearchStart(start)
	if next == nil {
		panic("kit: grid ReachWith requires a neighbor function")
	}
	return Reach([]Point{start}, next, maxDepth)
}

// Path returns the shortest path from start to a point satisfying goal, or nil.
// The start is not tested for passability. A nil passable function permits every
// cell; directions default to Dirs4.
func (g *Grid[T]) Path(start Point, goal func(Point) bool, passable func(T) bool, dirs ...[]Point) []Point {
	if goal == nil {
		panic("kit: grid Path requires a goal function")
	}
	return Path([]Point{start}, g.searchNext(g.searchDirs(start, dirs), passable), goal)
}

// PathWith is Path with a caller-provided neighbor function.
func (g *Grid[T]) PathWith(start Point, goal func(Point) bool, next func(Point) []Point) []Point {
	g.checkSearchStart(start)
	if next == nil || goal == nil {
		panic("kit: grid PathWith requires neighbor and goal functions")
	}
	return Path([]Point{start}, next, goal)
}

// Dijkstra returns settled costs and the first point satisfying goal, if any.
// goal may be nil to explore all reachable cells. cost returns the non-negative
// price of entering a cell and false for a wall; start costs zero and is not
// tested. Directions default to Dirs4.
func (g *Grid[T]) Dijkstra(start Point, cost func(T) (int, bool), goal func(Point) bool, dirs ...[]Point) (map[Point]int, Point, bool) {
	if cost == nil {
		panic("kit: grid Dijkstra requires a cost function")
	}
	directions := g.searchDirs(start, dirs)
	next := func(p Point) []Edge[Point] {
		var out []Edge[Point]
		for _, q := range g.Neighbors(p, directions) {
			if c, ok := cost(g.At(q)); ok {
				out = append(out, Edge[Point]{To: q, Cost: c})
			}
		}
		return out
	}
	return Dijkstra([]Point{start}, next, goal)
}

// DijkstraWith is Dijkstra with a caller-provided weighted neighbor function.
// The callback controls all movement; goal may be nil to explore all states.
func (g *Grid[T]) DijkstraWith(start Point, next func(Point) []Edge[Point], goal func(Point) bool) (map[Point]int, Point, bool) {
	g.checkSearchStart(start)
	if next == nil {
		panic("kit: grid DijkstraWith requires a weighted neighbor function")
	}
	return Dijkstra([]Point{start}, next, goal)
}

// AStar settles states in estimated-total-cost order and stops at the first state
// satisfying goal. The heuristic must be non-negative, admissible, and consistent.
// It returns settled costs and, if goal was reached, that state with ok=true.
func AStar[S comparable](starts []S, next func(S) []Edge[S], goal func(S) bool, heuristic func(S) int) (dist map[S]int, last S, ok bool) {
	if goal == nil || heuristic == nil {
		panic("kit: AStar requires goal and heuristic functions")
	}
	dist = map[S]int{}
	best := map[S]int{}
	h := &pq[S]{}
	for _, s := range starts {
		if _, seen := best[s]; seen {
			continue
		}
		estimate := heuristic(s)
		if estimate < 0 {
			panic("kit: AStar heuristic must be non-negative")
		}
		best[s] = 0
		heap.Push(h, item[S]{s: s, priority: estimate})
	}
	for h.Len() > 0 {
		it := heap.Pop(h).(item[S])
		if _, done := dist[it.s]; done {
			continue
		}
		dist[it.s] = it.cost
		if goal(it.s) {
			return dist, it.s, true
		}
		for _, e := range next(it.s) {
			if e.Cost < 0 {
				panic("kit: AStar edge costs must be non-negative")
			}
			c := it.cost + e.Cost
			if b, seen := best[e.To]; seen && c >= b {
				continue
			}
			estimate := heuristic(e.To)
			if estimate < 0 {
				panic("kit: AStar heuristic must be non-negative")
			}
			best[e.To] = c
			heap.Push(h, item[S]{s: e.To, cost: c, priority: c + estimate})
		}
	}
	return dist, last, false
}

// Trace finds a cheapest route from starts to a goal through a Dijkstra or
// AStar settled-cost map, using the same next function. It returns nil if no
// goal is reachable through the map. Starts must have a settled cost of zero.
func Trace[S comparable](starts []S, costs map[S]int, next func(S) []Edge[S], goal func(S) bool) []S {
	if goal == nil {
		panic("kit: Trace requires a goal function")
	}
	prev := map[S]S{}
	seen := map[S]bool{}
	var q []S
	for _, s := range starts {
		if c, ok := costs[s]; ok && c == 0 && !seen[s] {
			seen[s] = true
			q = append(q, s)
		}
	}
	var end S
	found := false
	for i := 0; i < len(q); i++ {
		s := q[i]
		if goal(s) && (!found || costs[s] < costs[end]) {
			end, found = s, true
		}
		if found && costs[s] >= costs[end] {
			continue
		}
		for _, e := range next(s) {
			if e.Cost < 0 {
				panic("kit: Trace edge costs must be non-negative")
			}
			c, ok := costs[e.To]
			if ok && !seen[e.To] && c >= e.Cost && c-e.Cost == costs[s] {
				seen[e.To] = true
				prev[e.To] = s
				q = append(q, e.To)
			}
		}
	}
	if !found {
		return nil
	}
	path := []S{end}
	for {
		p, ok := prev[end]
		if !ok {
			break
		}
		end = p
		path = append(path, end)
	}
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}

// Iterate applies step to s n times, detecting a repeat so huge n is cheap.
// S must be comparable.
func Iterate[S comparable](s S, step func(S) S, n int) S {
	seen := map[S]int{s: 0}
	hist := []S{s}
	for i := 1; i <= n; i++ {
		s = step(s)
		if j, ok := seen[s]; ok {
			return hist[j+(n-j)%(i-j)]
		}
		seen[s] = i
		hist = append(hist, s)
	}
	return s
}

// Cycle iterates step from s until a state repeats. It returns mu, the index of
// the first state in the cycle, and lam, the cycle length (state mu+lam == state mu).
func Cycle[S comparable](s S, step func(S) S) (mu, lam int) {
	seen := map[S]int{}
	for i := 0; ; i++ {
		if j, ok := seen[s]; ok {
			return j, i - j
		}
		seen[s] = i
		s = step(s)
	}
}
