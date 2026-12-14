package kit

import "testing"

func TestScan(t *testing.T) {
	var lo, hi, x, y int
	var c rune
	var w string
	Scan("8-11 l: qllk", "%d-%d %c: %s", &lo, &hi, &c, &w)
	if lo != 8 || hi != 11 || c != 'l' || w != "qllk" {
		t.Fatalf("got %d %d %c %q", lo, hi, c, w)
	}
	Scan("position=< 31351, -51811>", "position=<%d, %d>", &x, &y)
	if x != 31351 || y != -51811 {
		t.Fatalf("got %d %d", x, y)
	}
	if TryScan("rotate row y=3 by 2", "rect %dx%d", &x, &y) {
		t.Fatal("TryScan matched the wrong format")
	}
	if !TryScan("rect 3x2", "rect %dx%d", &x, &y) || x != 3 || y != 2 {
		t.Fatal("TryScan missed rect")
	}
}

func TestScanPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Scan did not panic on a mismatch")
		}
	}()
	var n int
	Scan("nope", "%d", &n)
}
