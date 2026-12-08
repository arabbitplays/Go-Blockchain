package sync

import (
	"reflect"
	"sync"
	"testing"
)

func TestConcurrentQueue_FIFOOrderAndSize(t *testing.T) {
	var q ConcurrentQueue[int]

	if got := q.Size(); got != 0 {
		t.Fatalf("expected initial size 0, got %d", got)
	}

	if val, ok := q.Head(); ok || val != 0 {
		t.Fatalf("expected empty Head() -> (0, false), got (%v, %v)", val, ok)
	}

	if val, ok := q.Pop(); ok || val != 0 {
		t.Fatalf("expected empty Pop() -> (0, false), got (%v, %v)", val, ok)
	}

	items := []int{10, 20, 30}

	q.Push(items[0])
	if got := q.Size(); got != 1 {
		t.Fatalf("after Push(%d), expected size 1, got %d", items[0], got)
	}
	// Head should peek the oldest element without removing it.
	if head, ok := q.Head(); !ok || head != items[0] {
		t.Fatalf("expected Head() -> (%d, true), got (%d, %v)", items[0], head, ok)
	}

	q.Push(items[1:]...)
	if got := q.Size(); got != len(items) {
		t.Fatalf("after variadic Push(%v), expected size %d, got %d", items[1:], len(items), got)
	}
	if head, ok := q.Head(); !ok || head != items[0] {
		t.Fatalf("expected Head() -> (%d, true), got (%d, %v)", items[0], head, ok)
	}

	var popped []int
	for i := range items {
		val, ok := q.Pop()
		if !ok {
			t.Fatalf("expected Pop() #%d to succeed", i+1)
		}
		popped = append(popped, val)

		expectedRemaining := len(items) - (i + 1)
		if got := q.Size(); got != expectedRemaining {
			t.Fatalf("after Pop #%d, expected size %d, got %d", i+1, expectedRemaining, got)
		}
	}

	if !reflect.DeepEqual(popped, items) {
		t.Fatalf("expected FIFO order %v, got %v", items, popped)
	}

	// Queue is empty again; verify zero value and false are returned.
	if val, ok := q.Pop(); ok || val != 0 {
		t.Fatalf("expected drained Pop() -> (0, false), got (%v, %v)", val, ok)
	}
	if val, ok := q.Head(); ok || val != 0 {
		t.Fatalf("expected drained Head() -> (0, false), got (%v, %v)", val, ok)
	}
}

func TestConcurrentQueue_InterleavedPushPopHeadSize(t *testing.T) {
	var q ConcurrentQueue[int]

	q.Push(1, 2)
	if v, ok := q.Pop(); !ok || v != 1 {
		t.Fatalf("expected 1, got %d (ok=%v)", v, ok)
	}
	if h, ok := q.Head(); !ok || h != 2 {
		t.Fatalf("expected head 2, got %d (ok=%v)", h, ok)
	}

	q.Push(3)
	if s := q.Size(); s != 2 {
		t.Fatalf("expected size 2, got %d", s)
	}

	if v, ok := q.Pop(); !ok || v != 2 {
		t.Fatalf("expected 2, got %d (ok=%v)", v, ok)
	}
	if v, ok := q.Pop(); !ok || v != 3 {
		t.Fatalf("expected 3, got %d (ok=%v)", v, ok)
	}
	if s := q.Size(); s != 0 {
		t.Fatalf("expected size 0, got %d", s)
	}
}

func TestConcurrentQueue_ConcurrentProducersAndConsumers(t *testing.T) {
	const (
		producers    = 8
		itemsPerProd = 500
		consumers    = 8
		batchSize    = 10
	)
	totalItems := producers * itemsPerProd

	var q ConcurrentQueue[int]
	var prodWG sync.WaitGroup
	var consWG sync.WaitGroup
	doneCh := make(chan struct{})

	// Start concurrent producers.
	prodWG.Add(producers)
	for p := 0; p < producers; p++ {
		go func(producerID int) {
			defer prodWG.Done()
			base := producerID * itemsPerProd
			for start := 0; start < itemsPerProd; start += batchSize {
				end := start + batchSize
				if end > itemsPerProd {
					end = itemsPerProd
				}
				batch := make([]int, 0, end-start)
				for i := start; i < end; i++ {
					batch = append(batch, base+i)
				}
				q.Push(batch...)
			}
		}(p)
	}

	// Start concurrent consumers.
	received := make(chan int, totalItems)
	consWG.Add(consumers)
	for c := 0; c < consumers; c++ {
		go func() {
			defer consWG.Done()
			for {
				if val, ok := q.Pop(); ok {
					received <- val
					continue
				}

				// The queue is empty right now. Keep trying while producers
				// may still be active; once they are done, drain and exit.
				select {
				case <-doneCh:
					// All producers are finished, but an item may have been
					// enqueued between the failed Pop above and doneCh closing.
					if val, ok := q.Pop(); ok {
						received <- val
						continue
					}
					return
				default:
				}
			}
		}()
	}

	// Signal completion only after every producer has stopped pushing.
	prodWG.Wait()
	close(doneCh)
	consWG.Wait()
	close(received)

	// Every produced value must be received exactly once.
	seen := make([]bool, totalItems)
	for val := range received {
		if val < 0 || val >= totalItems {
			t.Fatalf("received out-of-range value %d", val)
		}
		if seen[val] {
			t.Fatalf("received duplicate value %d", val)
		}
		seen[val] = true
	}

	for val, ok := range seen {
		if !ok {
			t.Fatalf("expected value %d to be received, but it was missing", val)
		}
	}
}

func TestConcurrentQueue_PushUnique(t *testing.T) {
	var q ConcurrentQueue[int]
	equal := func(a, b int) bool { return a == b }

	if !q.PushUnique(1, equal) {
		t.Fatal("expected first PushUnique to append")
	}
	if q.PushUnique(1, equal) {
		t.Fatal("expected duplicate PushUnique to be rejected")
	}
	if got := q.Size(); got != 1 {
		t.Fatalf("expected size 1 after duplicate PushUnique, got %d", got)
	}

	if !q.PushUnique(2, equal) {
		t.Fatal("expected distinct PushUnique to append")
	}
	if got, want := q.Filter(func(int) bool { return true }), []int{1, 2}; !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}

	// A duplicate is rejected even after the head has moved.
	if v, ok := q.Pop(); !ok || v != 1 {
		t.Fatalf("expected Pop 1, got (%d, %v)", v, ok)
	}
	if q.PushUnique(2, equal) {
		t.Fatal("expected existing element to be rejected after head moved")
	}
	if !q.PushUnique(1, equal) {
		t.Fatal("expected removed element to be appendable again")
	}
	if got, want := q.Filter(func(int) bool { return true }), []int{2, 1}; !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}

func TestConcurrentQueue_PushUniqueWrappedRing(t *testing.T) {
	var q ConcurrentQueue[int]
	equal := func(a, b int) bool { return a == b }

	// Fill and then move the head to force wrap-around.
	for i := 0; i < 40; i++ {
		q.Push(i)
	}
	for i := 0; i < 10; i++ {
		if v, ok := q.Pop(); !ok || v != i {
			t.Fatalf("expected Pop %d, got (%d, %v)", i, v, ok)
		}
	}
	for i := 40; i < 50; i++ {
		q.Push(i)
	}

	if q.PushUnique(25, equal) {
		t.Fatal("expected existing element in wrapped ring to be rejected")
	}
	if !q.PushUnique(100, equal) {
		t.Fatal("expected new element in wrapped ring to be appended")
	}

	var got []int
	for v := range q.Iterator() {
		got = append(got, v)
	}
	want := make([]int, 0, 41)
	for i := 10; i < 50; i++ {
		want = append(want, i)
	}
	want = append(want, 100)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}

func TestConcurrentQueue_PushUniqueConcurrent(t *testing.T) {
	const goroutines = 64
	equal := func(a, b int) bool { return a == b }

	var q ConcurrentQueue[int]
	results := make(chan bool, goroutines)
	var wg sync.WaitGroup

	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			results <- q.PushUnique(7, equal)
		}()
	}

	wg.Wait()
	close(results)

	inserted := 0
	for ok := range results {
		if ok {
			inserted++
		}
	}
	if inserted != 1 {
		t.Fatalf("expected exactly one concurrent insert, got %d", inserted)
	}
	if got := q.Size(); got != 1 {
		t.Fatalf("expected size 1, got %d", got)
	}

	// Distinct values must all be inserted.
	var distinct ConcurrentQueue[int]
	results = make(chan bool, goroutines)
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func(v int) {
			defer wg.Done()
			results <- distinct.PushUnique(v, equal)
		}(i)
	}

	wg.Wait()
	close(results)

	inserted = 0
	for ok := range results {
		if ok {
			inserted++
		}
	}
	if inserted != goroutines {
		t.Fatalf("expected %d inserts, got %d", goroutines, inserted)
	}
	if got := distinct.Size(); got != goroutines {
		t.Fatalf("expected size %d, got %d", goroutines, got)
	}
}

func TestConcurrentQueue_IterSnapshot(t *testing.T) {
	var q ConcurrentQueue[int]

	// Iterating an empty queue yields nothing.
	for range q.Iterator() {
		t.Fatal("expected no elements from an empty queue")
	}

	q.Push(1, 2, 3)

	// The iterator captures a snapshot, so later modifications are not seen.
	iter := q.Iterator()
	if v, ok := q.Pop(); !ok || v != 1 {
		t.Fatalf("expected Pop 1, got (%d, %v)", v, ok)
	}
	q.Push(4)

	var got []int
	for v := range iter {
		got = append(got, v)
	}
	if want := []int{1, 2, 3}; !reflect.DeepEqual(got, want) {
		t.Fatalf("expected snapshot %v, got %v", want, got)
	}

	// A fresh iterator reflects the current contents.
	got = got[:0]
	for v := range q.Iterator() {
		got = append(got, v)
	}
	if want := []int{2, 3, 4}; !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}

	// Breaking out of the loop early must stop the iteration.
	count := 0
	for range q.Iterator() {
		count++
		break
	}
	if count != 1 {
		t.Fatalf("expected early break after 1 element, got %d", count)
	}
}

func TestConcurrentQueue_IterWrappedRingOrder(t *testing.T) {
	var q ConcurrentQueue[int]

	q.Push(1, 2, 3)
	if v, ok := q.Pop(); !ok || v != 1 {
		t.Fatalf("expected Pop 1, got (%d, %v)", v, ok)
	}
	q.Push(4, 5)

	var got []int
	for v := range q.Iterator() {
		got = append(got, v)
	}
	if want := []int{2, 3, 4, 5}; !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}

func TestConcurrentQueue_Filter(t *testing.T) {
	var q ConcurrentQueue[int]

	// Filtering an empty queue yields no matches.
	if got := q.Filter(func(int) bool { return true }); len(got) != 0 {
		t.Fatalf("expected no matches on an empty queue, got %v", got)
	}

	q.Push(1, 2, 3, 4, 5)

	// Matching elements are returned in front-to-back order.
	got := q.Filter(func(v int) bool { return v%2 == 0 })
	if want := []int{2, 4}; !reflect.DeepEqual(got, want) {
		t.Fatalf("expected matches %v, got %v", want, got)
	}

	// No matches yields an empty result.
	if got := q.Filter(func(v int) bool { return v > 100 }); len(got) != 0 {
		t.Fatalf("expected no matches, got %v", got)
	}

	// Matching everything returns all elements.
	if got, want := q.Filter(func(int) bool { return true }), []int{1, 2, 3, 4, 5}; !reflect.DeepEqual(got, want) {
		t.Fatalf("expected all elements %v, got %v", want, got)
	}

	// Filter only reads the queue.
	if got := q.Size(); got != 5 {
		t.Fatalf("expected Filter to leave size at 5, got %d", got)
	}

	// The returned slice is not aliased to the internal storage.
	got = q.Filter(func(v int) bool { return v == 3 })
	got[0] = 99
	if again := q.Filter(func(v int) bool { return v == 3 }); !reflect.DeepEqual(again, []int{3}) {
		t.Fatalf("mutating the filter result changed the queue: got %v", again)
	}

	// Advance the head so the elements wrap around the ring buffer.
	if _, ok := q.Pop(); !ok {
		t.Fatal("expected Pop to succeed")
	}
	got = q.Filter(func(v int) bool { return v >= 3 })
	if want := []int{3, 4, 5}; !reflect.DeepEqual(got, want) {
		t.Fatalf("expected matches %v after the head moved, got %v", want, got)
	}
}

func TestConcurrentQueue_FilterWrappedRing(t *testing.T) {
	var q ConcurrentQueue[int]

	// Fill and then move the head to force wrap-around.
	for i := 0; i < 40; i++ {
		q.Push(i)
	}
	for i := 0; i < 10; i++ {
		if v, ok := q.Pop(); !ok || v != i {
			t.Fatalf("expected Pop %d, got (%d, %v)", i, v, ok)
		}
	}
	for i := 40; i < 50; i++ {
		q.Push(i)
	}

	got := q.Filter(func(v int) bool { return v%10 == 5 })
	want := []int{15, 25, 35, 45}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected matches %v, got %v", want, got)
	}
}

func TestConcurrentQueue_FilterVisitsEveryElementInOrder(t *testing.T) {
	var q ConcurrentQueue[int]

	q.Push(10, 20, 30)
	if v, ok := q.Pop(); !ok || v != 10 {
		t.Fatalf("expected Pop 10, got (%d, %v)", v, ok)
	}
	q.Push(40, 50)

	var visited []int
	q.Filter(func(v int) bool {
		visited = append(visited, v)
		return false
	})

	if want := []int{20, 30, 40, 50}; !reflect.DeepEqual(visited, want) {
		t.Fatalf("expected predicate to visit %v, got %v", want, visited)
	}
}

func TestConcurrentQueue_Delete(t *testing.T) {
	var q ConcurrentQueue[int]

	// Deleting from an empty queue is a no-op.
	q.Delete(func(int) bool { return true })
	if got := q.Size(); got != 0 {
		t.Fatalf("expected size 0 after Delete on empty queue, got %d", got)
	}

	// A predicate that matches nothing leaves the queue untouched.
	q.Push(1, 2, 3, 4, 5, 6)
	q.Delete(func(v int) bool { return v > 100 })
	if got := q.Size(); got != 6 {
		t.Fatalf("expected size 6 after no-op Delete, got %d", got)
	}

	// Delete every matching element and verify FIFO order of the remainder.
	q.Delete(func(v int) bool { return v%2 == 0 })
	var got []int
	for v := range q.Iterator() {
		got = append(got, v)
	}
	if want := []int{1, 3, 5}; !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %v after deleting evens, got %v", want, got)
	}
	if got := q.Size(); got != 3 {
		t.Fatalf("expected size 3 after deleting evens, got %d", got)
	}

	// Deleting all elements empties the queue and keeps it usable.
	q.Delete(func(int) bool { return true })
	if got := q.Size(); got != 0 {
		t.Fatalf("expected size 0 after deleting all elements, got %d", got)
	}
	if _, ok := q.Pop(); ok {
		t.Fatal("expected drained queue to be empty")
	}

	q.Push(10, 20)
	if got, ok := q.Pop(); !ok || got != 10 {
		t.Fatalf("expected Pop 10 after reuse, got (%d, %v)", got, ok)
	}
}

func TestConcurrentQueue_DeleteWrappedRing(t *testing.T) {
	var q ConcurrentQueue[int]

	// Fill and then move the head to force wrap-around.
	for i := 0; i < 40; i++ {
		q.Push(i)
	}
	for i := 0; i < 10; i++ {
		if v, ok := q.Pop(); !ok || v != i {
			t.Fatalf("expected Pop %d, got (%d, %v)", i, v, ok)
		}
	}
	for i := 40; i < 50; i++ {
		q.Push(i)
	}

	q.Delete(func(v int) bool { return v%10 == 5 })

	var got []int
	for v := range q.Iterator() {
		got = append(got, v)
	}
	want := make([]int, 0, 36)
	for i := 10; i < 50; i++ {
		if i%10 == 5 {
			continue
		}
		want = append(want, i)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}

func TestConcurrentQueue_Clear(t *testing.T) {
	var q ConcurrentQueue[int]

	// Clearing an empty queue should be a no-op.
	q.Clear()
	if got := q.Size(); got != 0 {
		t.Fatalf("Clear on empty queue: expected size 0, got %d", got)
	}
	if _, ok := q.Pop(); ok {
		t.Fatal("Clear on empty queue: expected Pop to return false")
	}

	// Clear should discard every queued item.
	items := make([]int, 10)
	for i := range items {
		items[i] = i
	}
	q.Push(items...)
	q.Clear()

	if got := q.Size(); got != 0 {
		t.Fatalf("after Clear: expected size 0, got %d", got)
	}
	if _, ok := q.Head(); ok {
		t.Fatal("after Clear: expected Head to return false")
	}
	if _, ok := q.Pop(); ok {
		t.Fatal("after Clear: expected Pop to return false")
	}

	// The queue should remain usable after Clear, with FIFO order restarting.
	q.Push(100, 200)
	if got := q.Size(); got != 2 {
		t.Fatalf("after reusing cleared queue: expected size 2, got %d", got)
	}
	if head, ok := q.Head(); !ok || head != 100 {
		t.Fatalf("after reusing cleared queue: expected Head 100, got (%d, %v)", head, ok)
	}
	for _, want := range []int{100, 200} {
		if got, ok := q.Pop(); !ok || got != want {
			t.Fatalf("after reusing cleared queue: expected Pop %d, got (%d, %v)", want, got, ok)
		}
	}
	if got := q.Size(); got != 0 {
		t.Fatalf("after draining reused queue: expected size 0, got %d", got)
	}
}
