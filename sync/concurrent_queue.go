package sync

import (
	"iter"
	"sync"
)

const initialCapacity = 32

// ConcurrentQueue is a dynamically growing FIFO queue that can be accessed
// from multiple goroutines. The zero value is ready to use.
type ConcurrentQueue[T any] struct {
	data    []T
	lock    sync.RWMutex
	headIdx int
	size    int
}

// Push appends elems to the back of the queue.
func (q *ConcurrentQueue[T]) Push(elems ...T) {
	q.lock.Lock()
	defer q.lock.Unlock()

	q.pushLocked(elems...)
}

// PushUnique appends elem to the back of the queue if no existing element is
// considered equal by equal. It reports whether elem was appended. The scan is
// performed while holding the write lock, so concurrent PushUnique calls with
// an equality comparator cannot insert duplicates.
func (q *ConcurrentQueue[T]) PushUnique(elem T, equal func(a, b T) bool) bool {
	q.lock.Lock()
	defer q.lock.Unlock()

	for i := 0; i < q.size; i++ {
		if equal(q.data[(q.headIdx+i)%len(q.data)], elem) {
			return false
		}
	}

	q.pushLocked(elem)
	return true
}

func (q *ConcurrentQueue[T]) pushLocked(elems ...T) {
	if len(q.data) == 0 {
		q.data = make([]T, initialCapacity)
	}

	newSize := q.size + len(elems)
	if newSize > len(q.data) {
		newCapacity := 2 * q.size
		for newCapacity < newSize {
			newCapacity *= 2
		}
		q.reallocate(newCapacity)
	}

	for i := range elems {
		index := (q.headIdx + q.size + i) % len(q.data)
		q.data[index] = elems[i]
	}

	q.size = newSize
}

// Pop removes and returns the element at the front of the queue. The second
// return value is false when the queue is empty.
func (q *ConcurrentQueue[T]) Pop() (T, bool) {
	q.lock.Lock()
	defer q.lock.Unlock()

	if q.size == 0 {
		var null T
		return null, false
	}

	result := q.data[q.headIdx]
	var null T
	q.data[q.headIdx] = null

	q.headIdx = (q.headIdx + 1) % len(q.data)
	q.size--

	if q.size == 0 {
		// reset the underlying slice to free memory
		q.initialize()
	}

	return result, true
}

// Head returns the element at the front of the queue without removing it. The
// second return value is false when the queue is empty.
func (q *ConcurrentQueue[T]) Head() (T, bool) {
	q.lock.RLock()
	defer q.lock.RUnlock()

	if q.size == 0 {
		var null T
		return null, false
	}

	return q.data[q.headIdx], true
}

// Size returns the number of elements in the queue.
func (q *ConcurrentQueue[T]) Size() int {
	q.lock.RLock()
	defer q.lock.RUnlock()

	return q.size
}

// Iterator returns an iterator over a snapshot of the queue's elements, from front
// to back. The snapshot is taken when Iterator is called, so elements pushed or
// removed afterwards do not affect the iteration.
func (q *ConcurrentQueue[T]) Iterator() iter.Seq[T] {
	q.lock.RLock()
	snapshot := make([]T, q.size)
	for i := range q.size {
		snapshot[i] = q.data[(q.headIdx+i)%len(q.data)]
	}
	q.lock.RUnlock()

	return func(yield func(T) bool) {
		for _, elem := range snapshot {
			if !yield(elem) {
				return
			}
		}
	}
}

// Filter returns the elements for which predicate returns true, in front to
// back order. It performs a linear scan over the elements.
func (q *ConcurrentQueue[T]) Filter(predicate func(T) bool) []T {
	q.lock.RLock()
	defer q.lock.RUnlock()

	var matches []T
	for i := 0; i < q.size; i++ {
		elem := q.data[(q.headIdx+i)%len(q.data)]
		if predicate(elem) {
			matches = append(matches, elem)
		}
	}

	return matches
}

// Delete removes all elements for which shouldDelete returns true, preserving
// the order of the remaining elements. It performs a linear scan over the
// elements.
func (q *ConcurrentQueue[T]) Delete(shouldDelete func(T) bool) {
	q.lock.Lock()
	defer q.lock.Unlock()

	if q.size == 0 {
		return
	}

	kept := make([]T, 0, q.size)
	for i := 0; i < q.size; i++ {
		elem := q.data[(q.headIdx+i)%len(q.data)]
		if !shouldDelete(elem) {
			kept = append(kept, elem)
		}
	}

	if len(kept) == 0 {
		q.initialize()
		return
	}

	q.data = kept
	q.headIdx = 0
	q.size = len(kept)
}

// Clear removes all elements from the queue and releases its storage.
func (q *ConcurrentQueue[T]) Clear() {
	q.lock.Lock()
	defer q.lock.Unlock()

	q.initialize()
}

func (q *ConcurrentQueue[T]) initialize() {
	q.data = make([]T, initialCapacity)
	q.size = 0
	q.headIdx = 0
}

func (q *ConcurrentQueue[T]) reallocate(newCapacity int) {
	if newCapacity == len(q.data) {
		return
	}

	if newCapacity < initialCapacity {
		newCapacity = initialCapacity
	}

	newData := make([]T, newCapacity)
	for i := 0; i < q.size; i++ {
		index := (q.headIdx + i) % len(q.data)
		newData[i] = q.data[index]
	}

	q.data = newData
	q.headIdx = 0
}
