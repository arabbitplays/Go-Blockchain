package sync

import "sync"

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
