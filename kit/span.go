package kit

import "sort"

// Span is an inclusive integer range Lo..Hi.
type Span struct{ Lo, Hi int }

// Len returns the number of integers in s (0 if Hi < Lo).
func (s Span) Len() int { return max(0, s.Hi-s.Lo+1) }

// Has reports whether v lies in s.
func (s Span) Has(v int) bool { return v >= s.Lo && v <= s.Hi }

// Intersect returns the overlap of s and o; ok is false if they are disjoint.
func (s Span) Intersect(o Span) (Span, bool) {
	r := Span{max(s.Lo, o.Lo), min(s.Hi, o.Hi)}
	return r, r.Lo <= r.Hi
}

// Sub returns the (0-2) pieces of s not covered by o, in order.
func (s Span) Sub(o Span) []Span {
	if _, ok := s.Intersect(o); !ok {
		return []Span{s}
	}
	var out []Span
	if s.Lo < o.Lo {
		out = append(out, Span{s.Lo, o.Lo - 1})
	}
	if s.Hi > o.Hi {
		out = append(out, Span{o.Hi + 1, s.Hi})
	}
	return out
}

// MergeSpans returns the sorted, disjoint union of spans, joining spans that
// overlap or touch (Hi+1 == Lo). The input is not modified.
func MergeSpans(spans []Span) []Span {
	s := append([]Span(nil), spans...)
	sort.Slice(s, func(i, j int) bool { return s[i].Lo < s[j].Lo })
	var out []Span
	for _, x := range s {
		if n := len(out); n > 0 && x.Lo <= out[n-1].Hi+1 {
			out[n-1].Hi = max(out[n-1].Hi, x.Hi)
		} else {
			out = append(out, x)
		}
	}
	return out
}
