package sync

import "sync"

// ConcurrentSlice is a dynamically growing slice that can be accessed from
// multiple goroutines. The zero value is ready to use.
type ConcurrentSlice[T comparable] struct {
	data []T
	lock sync.RWMutex
}

// Append adds the given elements to the end of the slice.
func (s *ConcurrentSlice[T]) Append(elems ...T) {
	if len(elems) == 0 {
		return
	}

	s.lock.Lock()
	defer s.lock.Unlock()

	s.ensureCapacity(len(elems))
	s.data = append(s.data, elems...)
}

// AppendUnique adds every element that is not already present and returns the
// elements that were actually inserted. Duplicates within elems are also
// skipped, and the existing order is preserved.
func (s *ConcurrentSlice[T]) AppendUnique(elems ...T) []T {
	if len(elems) == 0 {
		return nil
	}

	s.lock.Lock()
	defer s.lock.Unlock()

	s.ensureCapacity(len(elems))
	added := make([]T, 0, len(elems))
	for _, elem := range elems {
		if s.containsLocked(elem) {
			continue
		}
		s.data = append(s.data, elem)
		added = append(added, elem)
	}
	return added
}

// Get returns the element at index and whether the index was in range.
func (s *ConcurrentSlice[T]) Get(index int) (T, bool) {
	s.lock.RLock()
	defer s.lock.RUnlock()

	if index < 0 || index >= len(s.data) {
		var zero T
		return zero, false
	}

	return s.data[index], true
}

// Contains reports whether value is present in the slice.
func (s *ConcurrentSlice[T]) Contains(value T) bool {
	s.lock.RLock()
	defer s.lock.RUnlock()

	return s.containsLocked(value)
}

// Size returns the number of elements in the slice.
func (s *ConcurrentSlice[T]) Size() int {
	s.lock.RLock()
	defer s.lock.RUnlock()

	return len(s.data)
}

// Snapshot returns a copy of the current elements. The returned slice is not
// aliased to the internal storage, so callers may modify it freely.
func (s *ConcurrentSlice[T]) Snapshot() []T {
	s.lock.RLock()
	defer s.lock.RUnlock()

	result := make([]T, len(s.data))
	copy(result, s.data)
	return result
}

// Delete removes all elements for which shouldDelete returns true.
func (s *ConcurrentSlice[T]) Delete(shouldDelete func(T) bool) {
	s.lock.Lock()
	defer s.lock.Unlock()

	kept := s.data[:0]
	for _, elem := range s.data {
		if !shouldDelete(elem) {
			kept = append(kept, elem)
		}
	}
	// clear trailing references so removed elements can be GC'd
	var zero T
	for i := len(kept); i < len(s.data); i++ {
		s.data[i] = zero
	}
	s.data = kept
}

// Clear removes all elements and releases the underlying storage.
func (s *ConcurrentSlice[T]) Clear() {
	s.lock.Lock()
	defer s.lock.Unlock()

	s.data = nil
}

func (s *ConcurrentSlice[T]) containsLocked(value T) bool {
	for _, elem := range s.data {
		if elem == value {
			return true
		}
	}
	return false
}

func (s *ConcurrentSlice[T]) ensureCapacity(extra int) {
	if s.data != nil {
		return
	}

	capacity := initialCapacity
	if extra > capacity {
		capacity = extra
	}
	s.data = make([]T, 0, capacity)
}
