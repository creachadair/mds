package queue

import "testing"

func TestRemovalClearsSlot(t *testing.T) {
	first, second, third := 1, 2, 3
	q := NewSize[*int](2)
	q.Add(&first)
	q.Add(&second)

	front := q.head
	if got, ok := q.Pop(); !ok || got != &first {
		t.Fatalf("Pop() = (%v, %v), want (%p, true)", got, ok, &first)
	}
	if q.vs[front] != nil {
		t.Errorf("Pop retained the removed value at slot %d", front)
	}

	q.Add(&third)
	if got, ok := q.PopLast(); !ok || got != &third {
		t.Fatalf("PopLast() = (%v, %v), want (%p, true)", got, ok, &third)
	}
	if q.vs[front] != nil {
		t.Errorf("PopLast retained the removed value at wrapped slot %d", front)
	}

	if got, ok := q.PopLast(); !ok || got != &second {
		t.Fatalf("PopLast() = (%v, %v), want (%p, true)", got, ok, &second)
	}
	for i, item := range q.vs {
		if item != nil {
			t.Errorf("empty queue retains a value at slot %d", i)
		}
	}
}
