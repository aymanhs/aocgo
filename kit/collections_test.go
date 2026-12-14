package kit

import (
	"slices"
	"testing"
)

func TestSet(t *testing.T) {
	var s, other Set[string]
	if !s.Add("a") || !s.Add("b") || s.Add("a") || !s.Has("b") {
		t.Fatal("Set Add or Has failed")
	}
	if !s.Remove("a") || s.Remove("a") || !s.Add("a") {
		t.Fatal("Set Remove or reinsert failed")
	}
	other.Add("a")
	other.Add("c")
	for _, tt := range []struct {
		name string
		got  []string
		want []string
	}{
		{"values", s.Values(), []string{"b", "a"}},
		{"union", s.Union(&other).Values(), []string{"b", "a", "c"}},
		{"intersection", s.Intersect(&other).Values(), []string{"a"}},
		{"difference", s.Diff(&other).Values(), []string{"b"}},
	} {
		if !slices.Equal(tt.got, tt.want) {
			t.Errorf("%s = %v, want %v", tt.name, tt.got, tt.want)
		}
	}
	values := s.Values()
	values[0] = "changed"
	if !s.Has("b") || s.Has("changed") {
		t.Fatal("Values must return a copy")
	}
	s.Clear()
	if s.Len() != 0 || s.Has("a") || !s.Add("new") {
		t.Fatal("Set Clear or reuse failed")
	}
}

func TestCounter(t *testing.T) {
	var c Counter[string]
	c.Add("b")
	c.Add("a", 2)
	c.Add("b")
	c.Add("c")
	if c.Get("missing") != 0 || c.Len() != 3 {
		t.Fatal("Counter Get or Len failed")
	}
	if got, want := c.Entries(), []Count[string]{{"b", 2}, {"a", 2}, {"c", 1}}; !slices.Equal(got, want) {
		t.Fatalf("Entries = %v, want %v", got, want)
	}
	if got, want := c.LeastCommon(2), []Count[string]{{"c", 1}, {"b", 2}}; !slices.Equal(got, want) {
		t.Fatalf("LeastCommon = %v, want %v", got, want)
	}
	if got := c.MostCommon(0); len(got) != 0 {
		t.Fatalf("MostCommon(0) = %v", got)
	}
	c.Clear()
	if c.Get("a") != 0 || c.Len() != 0 || c.Add("a") != 1 {
		t.Fatal("Counter Clear or reuse failed")
	}
}

func TestCounterInvalidInput(t *testing.T) {
	for _, tt := range []struct {
		name string
		call func(*Counter[int])
	}{
		{"zero amount", func(c *Counter[int]) { c.Add(1, 0) }},
		{"multiple amounts", func(c *Counter[int]) { c.Add(1, 1, 2) }},
		{"negative limit", func(c *Counter[int]) { c.MostCommon(-1) }},
		{"overflow", func(c *Counter[int]) { c.Add(1, int(^uint(0)>>1)); c.Add(1) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic")
				}
			}()
			var c Counter[int]
			tt.call(&c)
		})
	}
}

func TestStackAndQueue(t *testing.T) {
	var stack Stack[[]int]
	var queue Queue[[]int]
	for _, n := range []int{1, 2, 3} {
		stack.Push([]int{n})
		queue.Push([]int{n})
	}
	if stack.Peek()[0] != 3 || queue.Peek()[0] != 1 {
		t.Fatal("Stack or Queue Peek failed")
	}
	for i := 1; i <= 3; i++ {
		if stack.Pop()[0] != 4-i || queue.Pop()[0] != i {
			t.Fatal("Stack or Queue order incorrect")
		}
	}
	stack.Push([]int{1})
	queue.Push([]int{1})
	stack.Clear()
	queue.Clear()
	if stack.Len() != 0 || queue.Len() != 0 {
		t.Fatal("Clear failed")
	}
}

func TestDeque(t *testing.T) {
	var d Deque[int]
	d.PushBack(1)
	d.PushBack(2)
	if d.PopFront() != 1 {
		t.Fatal("PopFront failed")
	}
	d.PushBack(3)
	d.PushFront(0)
	d.PushBack(4)
	if d.PeekFront() != 0 || d.PeekBack() != 4 || d.Len() != 4 {
		t.Fatal("Deque Peek or Len failed after wrap and growth")
	}
	for _, want := range []int{4, 3, 2, 0} {
		if got := d.PopBack(); got != want {
			t.Fatalf("PopBack = %d, want %d", got, want)
		}
	}
	d.PushFront(5)
	d.Clear()
	d.PushBack(6)
	if d.Len() != 1 || d.PopFront() != 6 {
		t.Fatal("Deque Clear or reuse failed")
	}
}

func TestCollectionsEmptyPanics(t *testing.T) {
	var stack Stack[int]
	var queue Queue[int]
	var deque Deque[int]
	for _, tt := range []struct {
		name string
		call func()
	}{
		{"stack pop", func() { stack.Pop() }},
		{"stack peek", func() { stack.Peek() }},
		{"queue pop", func() { queue.Pop() }},
		{"queue peek", func() { queue.Peek() }},
		{"deque pop front", func() { deque.PopFront() }},
		{"deque pop back", func() { deque.PopBack() }},
		{"deque peek front", func() { deque.PeekFront() }},
		{"deque peek back", func() { deque.PeekBack() }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic on empty collection")
				}
			}()
			tt.call()
		})
	}
}

func TestPriorityQueue(t *testing.T) {
	type value struct{ parts []int }
	var q PriorityQueue[value]
	q.Push(value{[]int{1}}, 3)
	q.Push(value{[]int{2}}, -1)
	q.Push(value{[]int{3}}, -1)
	if q.Len() != 3 || q.Peek().parts[0] != 2 || q.Len() != 3 {
		t.Fatal("peek should return the first minimum without removing it")
	}
	for _, want := range []int{2, 3, 1} {
		if got := q.Pop().parts[0]; got != want {
			t.Fatalf("Pop = %d, want %d", got, want)
		}
	}
	q.Push(value{[]int{4}}, 0)
	if got := q.Pop().parts[0]; got != 4 || q.Len() != 0 {
		t.Fatal("queue should be reusable after draining")
	}
	q.Push(value{[]int{5}}, 0)
	q.Clear()
	if q.Len() != 0 {
		t.Fatal("Clear should empty the queue")
	}
	q.Push(value{[]int{6}}, 0)
	if got := q.Pop().parts[0]; got != 6 {
		t.Fatalf("Pop after Clear = %d, want 6", got)
	}
}

func TestPriorityQueueEmptyPanics(t *testing.T) {
	for _, tt := range []struct {
		name string
		call func(*PriorityQueue[int])
	}{
		{"Pop", func(q *PriorityQueue[int]) { q.Pop() }},
		{"Peek", func(q *PriorityQueue[int]) { q.Peek() }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic on empty queue")
				}
			}()
			var q PriorityQueue[int]
			tt.call(&q)
		})
	}
}
