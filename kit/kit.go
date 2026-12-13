// Package kit is a small toolkit for writing Advent of Code solutions in plain Go:
// a generic Grid, Points, BFS/Dijkstra over any comparable state, and a Run that
// handles flags (input file, -gif, -ui) so main only solves the puzzle.
//
// Everything panics on bad input: these are run-once programs, a stack trace is the error handling.
package kit

import (
	"flag"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var opt struct {
	input, gif string
	ui         bool
	cell, fps  int
}

// Run parses the command line, calls solve, then writes/plays any frames recorded by Grid.Frame/Flood.
//
//	-i FILE   input file (default input.txt; a bare argument works too)
//	-gif OUT  write the recorded frames as a gif
//	-ui       play the recorded frames in the terminal
//	-cell N   gif pixels per grid cell (default 4)
//	-fps N    playback speed (default 30)
func Run(solve func()) {
	flag.StringVar(&opt.input, "i", "input.txt", "input file")
	flag.StringVar(&opt.gif, "gif", "", "write the recorded frames to this gif")
	flag.BoolVar(&opt.ui, "ui", false, "play the recorded frames in the terminal")
	flag.IntVar(&opt.cell, "cell", 4, "gif pixels per cell")
	flag.IntVar(&opt.fps, "fps", 30, "frames per second")
	flag.Parse()
	if flag.NArg() > 0 {
		opt.input = flag.Arg(0)
	}
	t0 := time.Now()
	solve()
	fmt.Println("time:", time.Since(t0).Round(time.Microsecond*100))
	finishViz()
}

// Input returns the puzzle input with trailing newlines removed.
func Input() string {
	b, err := os.ReadFile(opt.input)
	if err != nil {
		panic(err)
	}
	return strings.TrimRight(string(b), "\r\n")
}

// Lines returns Input split into lines.
func Lines() []string { return strings.Split(Input(), "\n") }

// Part prints a result as "part N: value"; ./aoc compares these lines with the stored answers.
func Part(n int, v any) { fmt.Printf("part %d: %v\n", n, v) }

var intRe = regexp.MustCompile(`-?\d+`)

// Ints extracts every (possibly negative) integer from s.
func Ints(s string) []int {
	var out []int
	for _, m := range intRe.FindAllString(s, -1) {
		n, err := strconv.Atoi(m)
		if err != nil {
			panic(err)
		}
		out = append(out, n)
	}
	return out
}

func Abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
