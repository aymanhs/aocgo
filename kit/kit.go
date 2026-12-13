// Package kit is a small toolkit for writing Advent of Code solutions in plain Go:
// a generic Grid, Points, BFS/Dijkstra over any comparable state, and Init/Done, which
// handle flags (input file, -gif, -ui) so main only solves the puzzle.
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

// Init parses the command line and starts the clock. Call it first in main, then defer Done:
//
//	kit.Init()
//	defer kit.Done()
//
// Flags:
//
//	-i FILE   input file (default input.txt; a bare argument works too)
//	-gif OUT  write the recorded frames as a gif
//	-ui       play the recorded frames in the terminal
//	-cell N   gif pixels per grid cell (default 4)
//	-fps N    playback speed (default 30)
func Init() {
	flag.StringVar(&opt.input, "i", "input.txt", "input file")
	flag.StringVar(&opt.gif, "gif", "", "write the recorded frames to this gif")
	flag.BoolVar(&opt.ui, "ui", false, "play the recorded frames in the terminal")
	flag.IntVar(&opt.cell, "cell", 4, "gif pixels per cell")
	flag.IntVar(&opt.fps, "fps", 30, "frames per second")
	flag.Parse()
	if flag.NArg() > 0 {
		opt.input = flag.Arg(0)
	}
	t0 = time.Now()
}

// Done prints the elapsed time, then writes/plays any frames recorded by Grid.Frame/Flood.
func Done() {
	fmt.Println("time:", time.Since(t0).Round(time.Microsecond*100))
	finishViz()
}

var t0 time.Time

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

// Fields returns each input line split on whitespace.
func Fields() [][]string {
	var out [][]string
	for _, l := range Lines() {
		out = append(out, strings.Fields(l))
	}
	return out
}

// IntLines returns the integers found on each input line.
func IntLines() [][]int {
	var out [][]int
	for _, l := range Lines() {
		out = append(out, Ints(l))
	}
	return out
}

// Sections returns the input's blank-line separated blocks, each as its lines.
func Sections() [][]string {
	var out [][]string
	for _, s := range strings.Split(Input(), "\n\n") {
		out = append(out, strings.Split(s, "\n"))
	}
	return out
}

// P1 and P2 print the answers for parts 1 and 2.
func P1(v any) { Part(1, v) }
func P2(v any) { Part(2, v) }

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
