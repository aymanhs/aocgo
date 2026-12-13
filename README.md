# aocgo

Advent of Code solutions in Go, with a tiny helper kit.

```
echo SESSION=<your adventofcode.com session cookie> > .env
./aoc                       # today: fetch, scaffold main.go, run samples + input
./aoc -y 2023 17 -w         # run a day and store its answers
./aoc -y 2023 10 -gif d10.gif       # or: --ui (terminal playback); extra flags go to the program
./aoc check                 # re-verify every stored answer
```

A day is just:

```go
func main() {
	kit.Run(func() {
		g := kit.Runes(kit.Input())
		dist := kit.Reach([]kit.Point{g.Find(kit.Is('S'))}, next, -1)
		g.Flood(dist)              // viz, only with -gif / -ui
		kit.Part(1, len(dist))
	})
}
```
