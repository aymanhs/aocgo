# aocgo

Advent of Code solutions in Go, with a tiny helper kit.

```
echo SESSION=<your adventofcode.com session cookie> > .env
./aoc                       # today: fetch, scaffold main.go, run samples + input
./aoc -y 2023 10 -gif d10.gif       # or: --ui (terminal playback); extra flags go to the program
./aoc check                 # re-verify every stored answer
./aoc answers               # scrape your puzzle answers from adventofcode.com into each ans
```

A day is just:

```go
func main() {
	kit.Init()
	defer kit.Done()

	g := kit.Runes()
	dist := g.Reach(g.Find(kit.Is('S')), func(c rune) bool { return c != '#' }, -1)
	g.Flood(dist)              // viz, only with -gif / -ui
	kit.P1(len(dist))
}
```

For integer math, `kit.GCD(a, b)` and `kit.LCM(a, b)` return non-negative
results and panic if the result overflows `int`. `kit.Mod(a, b)` and
`kit.DivMod(a, b)` use floor-division semantics, so `kit.Mod(-1, 5)` is `4`.
`kit.ISqrt`, `kit.ModPow`, `kit.ModInverse`, `kit.IsPrime`, `kit.Primes`,
`kit.Factorial`, and `kit.Choose` provide exact integer math; invalid inputs or
overflow panic. `kit.Primes` accepts limits up to 10,000,000.

Search includes `Reach`, `Path`, `Dijkstra`, and `AStar`. `Trace` reconstructs
a weighted route from the starts and settled costs; `Walk` and `Best` carry
accumulators through breadth-first and cheapest-first searches, respectively.
`Span` (inclusive range: `Intersect`, `Sub`, `Has`, `Len`) and `MergeSpans` cover interval puzzles.
`Point3` is the 3D point/vector (`Add`, `Sub`, `Mul`, `Dot`, `Cross`, `Manhattan`, `Neighbors6/26`). `Scan(line, "%d-%d", &a, &b)` is
`fmt.Sscanf` that panics on a mismatch (`TryScan` returns a bool for mixed formats).
`Iterate(s, step, n)` runs a comparable state n steps with cycle detection, and
`Cycle` returns the tail and cycle length. `DijkstraAll` keeps every tied cheapest predecessor and `Back` walks them to the
states on any best route (e.g. "tiles on a best path").
For grids, `g.Reach`, `g.Path`, and `g.Dijkstra` handle neighbors and walls;
they default to four-way movement and accept an optional directions slice.
`g.Path(start, kit.Is(end), passable)` finds a route; weighted searches use
`g.Dijkstra(start, cost, goal)`, where `cost(cell)` returns `(int, bool)` and
false marks a wall. A nil goal explores all reachable cells.
For custom movement, `g.ReachWith` and `g.PathWith` accept a neighbor callback;
`g.DijkstraWith` accepts a weighted neighbor callback, which can use both
endpoints to calculate a cost.

`g.Copy()`, `g.Transpose()`, `g.RotateCW()`, and `g.RotateCCW()` return new
grids with independent cell storage. Cell values are copied by assignment.
`Point` also has `Distance`, `InRect`, `Neighbors4`, and `Neighbors8` helpers.

Generic `kit.Set[T]`, `Counter[T]`, `Stack[T]`, `Queue[T]`, `Deque[T]` and
`PriorityQueue[T]` are ready to use as zero values. Sets and counters preserve
insertion order; priority queues pop the lowest priority first, with FIFO ties.
Popping or peeking an empty collection panics. These collections must not be
copied after first use.
