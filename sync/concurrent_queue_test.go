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
