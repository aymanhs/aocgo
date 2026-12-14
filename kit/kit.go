// Package kit is a small toolkit for writing Advent of Code solutions in plain Go:
// a generic Grid, Points (including Manhattan distance), BFS, Dijkstra, and A*
// search over comparable states. Init/Done handle flags (input file, -gif, -ui)
// so main only solves the puzzle.
//
// Everything panics on bad input: these are run-once programs, a stack trace is the error handling.
package kit

import (
	"flag"
	"fmt"
	"math/big"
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

// Input returns the puzzle input with CRLF line endings turned into LF and trailing newlines removed.
func Input() string {
	b, err := os.ReadFile(opt.input)
	if err != nil {
		panic(err)
	}
	return strings.TrimRight(strings.ReplaceAll(string(b), "\r\n", "\n"), "\r\n")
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

// Mod returns the remainder for floor division. A nonzero result has the
// divisor's sign. It panics if b is zero.
func Mod(a, b int) int {
	if b == 0 {
		panic("kit: Mod divisor is zero")
	}
	r := a % b
	if r != 0 && (r < 0) != (b < 0) {
		r += b
	}
	return r
}

// DivMod returns the floor quotient and corresponding remainder of a / b.
// It panics if b is zero or the quotient cannot be represented as an int.
func DivMod(a, b int) (int, int) {
	if b == 0 {
		panic("kit: DivMod divisor is zero")
	}
	if a == -int(^uint(0)>>1)-1 && b == -1 {
		panic("kit: DivMod quotient overflows int")
	}
	q, r := a/b, Mod(a, b)
	if r != 0 && (a < 0) != (b < 0) {
		q--
	}
	return q, r
}

// GCD returns the non-negative greatest common divisor of a and b.
// It panics if the result cannot be represented as an int.
func GCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	a = Abs(a)
	if a < 0 {
		panic("kit: GCD overflows int")
	}
	return a
}

// LCM returns the non-negative least common multiple of a and b.
// It panics if the result cannot be represented as an int.
func LCM(a, b int) int {
	if a == 0 || b == 0 {
		return 0
	}
	a = Abs(a / GCD(a, b))
	b = Abs(b)
	if a < 0 || b < 0 || a > int(^uint(0)>>1)/b {
		panic("kit: LCM overflows int")
	}
	return a * b
}

// ISqrt returns floor(sqrt(n)). It panics when n is negative.
func ISqrt(n int) int {
	if n < 0 {
		panic("kit: ISqrt requires a non-negative integer")
	}
	return int(new(big.Int).Sqrt(big.NewInt(int64(n))).Int64())
}

// ModPow returns base^exp modulo modulus. exp must be non-negative and
// modulus positive.
func ModPow(base, exp, modulus int) int {
	if exp < 0 || modulus <= 0 {
		panic("kit: ModPow requires a non-negative exponent and positive modulus")
	}
	b := big.NewInt(int64(base))
	e := big.NewInt(int64(exp))
	m := big.NewInt(int64(modulus))
	return int(new(big.Int).Exp(b, e, m).Int64())
}

// ModInverse returns the multiplicative inverse of a modulo modulus.
// It panics unless modulus > 1 and a and modulus are coprime.
func ModInverse(a, modulus int) int {
	if modulus <= 1 {
		panic("kit: ModInverse requires a modulus greater than one")
	}
	m := big.NewInt(int64(modulus))
	inv := new(big.Int).ModInverse(big.NewInt(int64(a)), m)
	if inv == nil {
		panic("kit: ModInverse requires coprime values")
	}
	return int(inv.Int64())
}

// IsPrime reports whether n is prime.
func IsPrime(n int) bool {
	if n < 2 {
		return false
	}
	return big.NewInt(int64(n)).ProbablyPrime(20)
}

const maxPrimeLimit = 10_000_000

// Primes returns all primes <= limit. It panics if limit exceeds 10,000,000.
func Primes(limit int) []int {
	if limit < 2 {
		return nil
	}
	if limit > maxPrimeLimit {
		panic("kit: Primes limit exceeds 10,000,000")
	}
	composite := make([]bool, limit+1)
	for p := 2; p <= limit/p; p++ {
		if !composite[p] {
			for n := p * p; n <= limit; n += p {
				composite[n] = true
			}
		}
	}
	primes := make([]int, 0)
	for n := 2; n <= limit; n++ {
		if !composite[n] {
			primes = append(primes, n)
		}
	}
	return primes
}

// Factorial returns n!. It panics if n is negative or the result overflows int.
func Factorial(n int) int {
	if n < 0 {
		panic("kit: Factorial requires a non-negative integer")
	}
	maxInt := int(^uint(0) >> 1)
	result := 1
	for i := 2; i <= n; i++ {
		if result > maxInt/i {
			panic("kit: Factorial overflows int")
		}
		result *= i
	}
	return result
}

// Choose returns the binomial coefficient n choose k. It panics unless
// 0 <= k <= n or if the result overflows int.
func Choose(n, k int) int {
	if n < 0 || k < 0 || k > n {
		panic("kit: Choose requires 0 <= k <= n")
	}
	k = min(k, n-k)
	result := big.NewInt(1)
	maxInt := big.NewInt(int64(int(^uint(0) >> 1)))
	for i := 1; i <= k; i++ {
		result.Mul(result, big.NewInt(int64(n-k+i)))
		result.Div(result, big.NewInt(int64(i)))
		if result.Cmp(maxInt) > 0 {
			panic("kit: Choose overflows int")
		}
	}
	return int(result.Int64())
}
