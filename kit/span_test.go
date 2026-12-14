package kit

import (
	"reflect"
	"testing"
)

func TestSpan(t *testing.T) {
	a := Span{1, 10}
	if a.Len() != 10 || (Span{3, 2}).Len() != 0 || !a.Has(10) || a.Has(11) {
		t.Fatal("Len/Has")
	}
	if r, ok := a.Intersect(Span{5, 20}); !ok || r != (Span{5, 10}) {
		t.Fatalf("Intersect = %v %v", r, ok)
	}
	if _, ok := a.Intersect(Span{11, 12}); ok {
		t.Fatal("disjoint intersect")
	}
	for _, c := range []struct {
		o    Span
		want []Span
	}{
		{Span{4, 6}, []Span{{1, 3}, {7, 10}}},
		{Span{0, 4}, []Span{{5, 10}}},
		{Span{8, 20}, []Span{{1, 7}}},
		{Span{0, 20}, nil},
		{Span{20, 30}, []Span{{1, 10}}},
	} {
		if got := a.Sub(c.o); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Sub(%v) = %v, want %v", c.o, got, c.want)
		}
	}
}

func TestMergeSpans(t *testing.T) {
	in := []Span{{5, 8}, {1, 3}, {4, 4}, {20, 30}, {22, 25}}
	got := MergeSpans(in)
	if want := []Span{{1, 8}, {20, 30}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("MergeSpans = %v, want %v", got, want)
	}
	if in[0] != (Span{5, 8}) {
		t.Fatal("input modified")
	}
}
