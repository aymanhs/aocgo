package kit

import (
	"container/heap"
	"slices"
	"sort"
)

// Set holds comparable values in insertion order. Its zero value is ready to use.
// Remove takes linear time. A Set must not be copied after first use.
type Set[T comparable] struct {
	index  map[T]int
	values []T
}

func (s *Set[T]) Len() int { return len(s.values) }

// Add inserts v and reports whether it was new.
func (s *Set[T]) Add(v T) bool {
	if s.Has(v) {
		return false
	}
	if s.index == nil {
		s.index = make(map[T]int)
	}
	s.index[v] = len(s.values)
	s.values = append(s.values, v)
	return true
}

func (s *Set[T]) Has(v T) bool {
	_, ok := s.index[v]
	return ok
}

// Remove deletes v and reports whether it was present.
func (s *Set[T]) Remove(v T) bool {
	i, ok := s.index[v]
	if !ok {
		return false
	}
	delete(s.index, v)
	s.values = slices.Delete(s.values, i, i+1)
	for j := i; j < len(s.values); j++ {
		s.index[s.values[j]] = j
	}
	return true
}

// Values returns a copy in insertion order.
func (s *Set[T]) Values() []T { return slices.Clone(s.values) }

func (s *Set[T]) Clear() { s.index, s.values = nil, nil }

// Union returns a new set with s's values followed by new values from other.
func (s *Set[T]) Union(other *Set[T]) *Set[T] {
	out := &Set[T]{}
	for _, v := range s.values {
		out.Add(v)
	}
	for _, v := range other.values {
		out.Add(v)
	}
	return out
}

// Intersect returns a new set of values in both sets, in s's order.
func (s *Set[T]) Intersect(other *Set[T]) *Set[T] {
	out := &Set[T]{}
	for _, v := range s.values {
		if other.Has(v) {
			out.Add(v)
		}
	}
	return out
}

// Diff returns a new set of values in s but not other, in s's order.
func (s *Set[T]) Diff(other *Set[T]) *Set[T] {
	out := &Set[T]{}
	for _, v := range s.values {
		if !other.Has(v) {
			out.Add(v)
		}
	}
	return out
}

// Count is a value and its frequency in a Counter.
type Count[T comparable] struct {
	Value T
	Count int
}

// Counter counts comparable values. Its zero value is ready to use.
// Equal counts are ranked in insertion order. A Counter must not be copied after first use.
type Counter[T comparable] struct {
	counts map[T]int
	order  []T
}

func (c *Counter[T]) Len() int            { return len(c.order) }
func (c *Counter[T]) Get(v T) int         { return c.counts[v] }
func (c *Counter[T]) Clear()              { c.counts, c.order = nil, nil }
func (c *Counter[T]) Entries() []Count[T] { return c.ranked(false, nil) }

// Add increments v by one, or by the supplied positive amount, and returns its new count.
func (c *Counter[T]) Add(v T, amount ...int) int {
	n := 1
	if len(amount) > 1 {
		panic("kit: Counter.Add accepts at most one amount")
	}
	if len(amount) == 1 {
		n = amount[0]
	}
	if n <= 0 {
		panic("kit: Counter.Add amount must be positive")
	}
	if c.counts[v] > int(^uint(0)>>1)-n {
		panic("kit: Counter.Add overflows int")
	}
	if c.counts == nil {
		c.counts = make(map[T]int)
	}
	if c.counts[v] == 0 {
		c.order = append(c.order, v)
	}
	c.counts[v] += n
	return c.counts[v]
}

// MostCommon returns entries in descending count order, optionally limited to n.
func (c *Counter[T]) MostCommon(n ...int) []Count[T] { return c.ranked(false, n) }

// LeastCommon returns entries in ascending count order, optionally limited to n.
func (c *Counter[T]) LeastCommon(n ...int) []Count[T] { return c.ranked(true, n) }

func (c *Counter[T]) ranked(ascending bool, n []int) []Count[T] {
	if len(n) > 1 || len(n) == 1 && n[0] < 0 {
		panic("kit: Counter ranking requires at most one non-negative limit")
	}
	out := make([]Count[T], 0, len(c.order))
	for _, v := range c.order {
		out = append(out, Count[T]{v, c.counts[v]})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if ascending {
			return out[i].Count < out[j].Count
		}
		return out[i].Count > out[j].Count
	})
	if len(n) == 1 && n[0] < len(out) {
		out = out[:n[0]]
	}
	return out
}

// Stack is a last-in, first-out collection. Its zero value is ready to use.
// A Stack must not be copied after first use.
type Stack[T any] struct{ items []T }

func (s *Stack[T]) Len() int { return len(s.items) }
func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }
func (s *Stack[T]) Clear()   { s.items = nil }
func (s *Stack[T]) Peek() T {
	if s.Len() == 0 {
		panic("kit: Peek on empty stack")
	}
	return s.items[len(s.items)-1]
}
func (s *Stack[T]) Pop() T {
	v := s.Peek()
	i := len(s.items) - 1
	var zero T
	s.items[i] = zero
	s.items = s.items[:i]
	return v
}

// Deque is a double-ended queue. Its zero value is ready to use.
// A Deque must not be copied after first use.
type Deque[T any] struct {
	items []T
	head  int
	size  int
}

func (d *Deque[T]) Len() int { return d.size }

func (d *Deque[T]) grow() {
	if d.size < len(d.items) {
		return
	}
	items := make([]T, 2*len(d.items)+1)
	for i := 0; i < d.size; i++ {
		items[i] = d.items[(d.head+i)%len(d.items)]
	}
	d.items, d.head = items, 0
}

func (d *Deque[T]) PushBack(v T) {
	d.grow()
	d.items[(d.head+d.size)%len(d.items)] = v
	d.size++
}

func (d *Deque[T]) PushFront(v T) {
	d.grow()
	d.head = (d.head + len(d.items) - 1) % len(d.items)
	d.items[d.head] = v
	d.size++
}

func (d *Deque[T]) PeekFront() T {
	if d.size == 0 {
		panic("kit: PeekFront on empty deque")
	}
	return d.items[d.head]
}

func (d *Deque[T]) PeekBack() T {
	if d.size == 0 {
		panic("kit: PeekBack on empty deque")
	}
	return d.items[(d.head+d.size-1)%len(d.items)]
}

func (d *Deque[T]) PopFront() T {
	v := d.PeekFront()
	var zero T
	d.items[d.head] = zero
	d.head = (d.head + 1) % len(d.items)
	d.size--
	return v
}

func (d *Deque[T]) PopBack() T {
	v := d.PeekBack()
	i := (d.head + d.size - 1) % len(d.items)
	var zero T
	d.items[i] = zero
	d.size--
	return v
}

func (d *Deque[T]) Clear() { d.items, d.head, d.size = nil, 0, 0 }

// Queue is a first-in, first-out collection. Its zero value is ready to use.
// A Queue must not be copied after first use.
type Queue[T any] struct{ deque Deque[T] }

func (q *Queue[T]) Len() int { return q.deque.Len() }
func (q *Queue[T]) Push(v T) { q.deque.PushBack(v) }
func (q *Queue[T]) Peek() T  { return q.deque.PeekFront() }
func (q *Queue[T]) Pop() T   { return q.deque.PopFront() }
func (q *Queue[T]) Clear()   { q.deque.Clear() }

// PriorityQueue is a min-priority queue; equal priorities are popped FIFO.
// Its zero value is ready to use. It must not be copied after first use.
type PriorityQueue[T any] struct {
	items pq[T]
	seq   int
}

// Len returns the number of items.
func (q *PriorityQueue[T]) Len() int { return len(q.items) }

// Push adds an item with the given priority.
func (q *PriorityQueue[T]) Push(value T, priority int) {
	heap.Push(&q.items, item[T]{s: value, priority: priority, seq: q.seq})
	q.seq++
}

// Peek returns the lowest-priority item, panicking if the queue is empty.
func (q *PriorityQueue[T]) Peek() T {
	if q.Len() == 0 {
		panic("kit: Peek on empty priority queue")
	}
	return q.items[0].s
}

// Pop removes and returns the lowest-priority item, panicking if empty.
func (q *PriorityQueue[T]) Pop() T {
	if q.Len() == 0 {
		panic("kit: Pop on empty priority queue")
	}
	v := heap.Pop(&q.items).(item[T]).s
	if q.Len() == 0 {
		q.seq = 0
	}
	return v
}

// Clear removes all items.
func (q *PriorityQueue[T]) Clear() {
	q.items = nil
	q.seq = 0
}
