// Copyright (C) Michael J. Fromberger. All Rights Reserved.

// Package queue implements an array-based FIFO queue.
package queue

import (
	"slices"

	"github.com/creachadair/mds/slice"
)

// Queue is an array-based queue of values.  A zero Queue is ready for use.
// Items can be added and removed at either end of the queue.  Use [Queue.Add]
// and [Queue.Pop] for first-in, first-out semantics; use [Queue.Push] and
// [Queue.PopLast] for last-in, first-out semantics.
//
// Add, Push, Pop, and PopLast operations take amortized O(1) time and storage.
// All other operations on a Queue are constant time and space.
type Queue[T any] struct {
	vs   []T
	head int
	n    int
}

// New constructs a new empty [Queue].
func New[T any]() *Queue[T] { return new(Queue[T]) }

// NewSize constructs a new empty [Queue] with storage pre-allocated for n
// items.  The queue will automatically grow beyond the initial size as needed.
func NewSize[T any](n int) *Queue[T] { return New[T]().Grow(n) }

// Grow increases the allocated capacity of q, if necessary, to guarantee space
// for another n elements. The existing contents of q are not changed.
// It will panic if n is negative or too large to be allocated.
// Grow returns q to allow chaining.
func (q *Queue[T]) Grow(n int) *Queue[T] {
	if q.head > 0 {
		slice.Rotate(q.vs, -q.head)
		q.head = 0
	}
	w := slices.Grow(q.vs, n)
	q.vs = w[:cap(w)]
	return q
}

// Add adds v to the end (tail) of q.
func (q *Queue[T]) Add(v T) {
	if q.n < len(q.vs) {
		// We have spaces left in the buffer.
		pos := q.head + q.n
		if pos >= len(q.vs) {
			pos -= len(q.vs)
		}
		q.vs[pos] = v
		q.n++
		return
	}

	if q.head > 0 {
		// Shift the existing items to initial position so that the append below
		// can handle extending the buffer. This costs O(1) space, O(n) time; but
		// we amortize this against the allocation we're (probably) going to do.
		slice.Rotate(q.vs, -q.head)
		q.head = 0
	}

	// The buffer is in the initial regime, head == 0.
	w := append(slices.Grow(q.vs, 2*q.n), v)
	q.vs = w[:cap(w)]
	q.n++
}

// Push adds v to the front (head) of q.
func (q *Queue[T]) Push(v T) {
	if q.n < len(q.vs) {
		// We have spaces left in the buffer.
		pos := q.head - 1
		if pos < 0 {
			pos = len(q.vs) - 1
		}
		q.vs[pos] = v
		q.head = pos
		q.n++
		return
	}

	if q.head > 0 {
		slice.Rotate(q.vs, -q.head) // as in Add
		q.head = 0
	}

	w := slices.Grow(q.vs, max(1, 2*q.n))
	q.vs = w[:cap(w)]
	q.head = len(q.vs) - 1
	q.vs[q.head] = v
	q.n++
}

// IsEmpty reports whether q is empty.
func (q *Queue[T]) IsEmpty() bool { return q.n == 0 }

// Len reports the number of entries in q.
func (q *Queue[T]) Len() int { return q.n }

// Clear discards all the values in q, leaving it empty.
func (q *Queue[T]) Clear() { q.vs, q.head, q.n = nil, 0, 0 }

// Front returns the frontmost (oldest) element of q.  If q is empty, Front
// returns a zero value. This is equivalent to Peek(0).
func (q *Queue[T]) Front() T { v, _ := q.Peek(0); return v }

// Back returns the backmost (newest) element of q.  If q is empty, Back
// returns a zero value. This is equivalent to Peek(-1).
func (q *Queue[T]) Back() T { v, _ := q.Peek(-1); return v }

// Peek reports whether q has a value at offset n from the front of the queue,
// and if so returns its value. Peek(0) returns the same value as [Queue.Front].
// Negative offsets count forward from the back of the queue.
func (q *Queue[T]) Peek(n int) (T, bool) {
	if n < 0 {
		n += q.n
	}
	if n < 0 || n >= q.n {
		var zero T
		return zero, false
	}
	p := (q.head + n) % len(q.vs)
	return q.vs[p], true
}

// Pop reports whether q is non-empty, and if so removes and returns its
// frontmost (oldest) value. If q is empty, Pop returns a zero value.
func (q *Queue[T]) Pop() (T, bool) {
	if q.n == 0 {
		var zero T
		return zero, false
	}
	out := q.vs[q.head]
	var zero T
	q.vs[q.head] = zero
	q.n--
	if q.n == 0 {
		q.head = 0 // reset to initial conditions
	} else {
		q.head = (q.head + 1) % len(q.vs)
	}
	return out, true
}

// PopLast reports whether q is non-empty, and if so removes and returns its
// rearmost (newest) value. If q is empty, PopLast returns a zero value.
func (q *Queue[T]) PopLast() (T, bool) {
	if q.n == 0 {
		var zero T
		return zero, false
	}
	pos := q.head + q.n - 1
	if pos >= len(q.vs) {
		pos -= len(q.vs)
	}
	out := q.vs[pos]
	var zero T
	q.vs[pos] = zero
	q.n--
	if q.n == 0 {
		q.head = 0 // reset to initial conditions
	}
	return out, true
}

// Each is a range function that calls f with each value, in q, in order from
// oldest to newest.  If f returns false, Each returns immediately.
func (q *Queue[T]) Each(f func(T) bool) {
	cur := q.head
	for range q.n {
		if !f(q.vs[cur]) {
			return
		}
		cur = (cur + 1) % len(q.vs)
	}
}

// Slice returns a slice of the values of q in order from oldest to newest.
// If q is empty, Slice returns nil.
func (q *Queue[T]) Slice() []T { return q.Append(nil) }

// Append appends the values of q to ts in order from oldest to newest, and
// returns the resulting slice.
func (q *Queue[T]) Append(ts []T) []T {
	buf := slices.Grow(ts, q.n)
	cur := q.head
	for range q.n {
		buf = append(buf, q.vs[cur])
		cur = (cur + 1) % len(q.vs)
	}
	return buf
}

/*
  A queue is an expanding ring buffer with amortized O(1) access.

  The queue tracks a buffer (buf) and two values, the head (H) is the offset of
  the oldest item in the queue (if any), and the length (n) is the number of
  queue entries.

  Initially the queue is empty, n = 0 and H = 0.

  As long as there is unused space, n < len(buf), we can add to the queue by
  simply bumping the length and storing the item in the next unused slot.

  When items are removed from the queue, H moves forward, leaving spaces at the
  beginning of the ring:

  * * * d e f g h i
  - - - - - - - - -
        H

  In this regime, a new item (j) wraps around and consumes an empty slot:

  j * * d e f g h i
  - - - - - - - - -
  ^     H

  If the queue is empty after removing an item (n = 0), we can reset to the
  initial condition by setting H = 0, since it no longer matters where H is
  when there are no values.

  Once the buffer fills (n = len(buf)), there are two cases to consider: In the
  simple case, when H == 0, new items are appended to the end, extending the
  buffer (and the append function handles amortized allocation for us):

  a b c d e f g
  - - - - - - -
  H             ^ next

  On the other hand, if H > 0, we cannot append directly to the end of buf,
  because that will put it out of order with respect to the offsets < H.  To
  fix this, we rotate the contents of buf forward so that H = 0 again, at which
  point we can now safely append again:

  1. Before insert, the buffer is full with H > 0:

    j k l d e f g h i
    - - - - - - - - -
          H

  2. Rotate the elements down to offset 0. This can be done in O(n) time
     in-place by chasing the cycles of the rotation:

    < < < rotate

    d e f g h i j k l
    - - - - - - - - -
    H

  At this point we are back in the initial regime. We can append m to grow buf:

    d e f g h i j k l m
    - - - - - - - - - -
    H
*/
