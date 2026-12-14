package intcode

import (
	"reflect"
	"testing"
)

func TestQuine(t *testing.T) { // day 9: relative mode and growing memory
	p := []int{109, 1, 204, -1, 1001, 100, 1, 100, 1008, 100, 16, 101, 1006, 101, 0, 99}
	if got := New(p).Run(); !reflect.DeepEqual(got, p) {
		t.Fatalf("quine = %v", got)
	}
}

func TestBigNumbers(t *testing.T) {
	if got := New([]int{1102, 34915192, 34915192, 7, 4, 7, 99, 0}).Run(); got[0] != 1219070632396864 {
		t.Fatalf("got %v", got)
	}
}

func TestCompareAndResume(t *testing.T) {
	// reads one input, outputs 1 if it equals 8 else 0 (position mode)
	p := []int{3, 9, 8, 9, 10, 9, 4, 9, 99, -1, 8}
	m := New(p)
	if out := m.Run(); len(out) != 0 || m.Halted {
		t.Fatalf("should block on input, got %v halted=%v", out, m.Halted)
	}
	c := m.Clone()
	if out := m.Run(8); !reflect.DeepEqual(out, []int{1}) || !m.Halted {
		t.Fatalf("m.Run(8) = %v", out)
	}
	if out := c.Run(7); !reflect.DeepEqual(out, []int{0}) {
		t.Fatalf("clone Run(7) = %v", out)
	}
}
