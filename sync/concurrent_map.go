package sync

import "sync"

// ConcurrentMap is a key-value map that can be accessed from multiple
// goroutines. The zero value is ready to use.
type ConcurrentMap[K comparable, V any] struct {
	data map[K]V
	lock sync.RWMutex
}

// Set stores value under key, replacing an existing value.
func (m *ConcurrentMap[K, V]) Set(key K, value V) {
	m.lock.Lock()
	defer m.lock.Unlock()

	if m.data == nil {
		m.data = make(map[K]V)
	}
	m.data[key] = value
}

// Contains reports whether key exists in the map.
func (m *ConcurrentMap[K, V]) Contains(key K) bool {
	m.lock.RLock()
	defer m.lock.RUnlock()

	_, ok := m.data[key]
	return ok
}

// Get returns the value stored under key, or the zero value if key is absent.
func (m *ConcurrentMap[K, V]) Get(key K) V {
	m.lock.RLock()
	defer m.lock.RUnlock()

	return m.data[key]
}

// Delete removes key from the map. Deleting a missing key is a no-op.
func (m *ConcurrentMap[K, V]) Delete(key K) {
	m.lock.Lock()
	defer m.lock.Unlock()

	delete(m.data, key)
}

// SetUnique stores value under key only if key does not already exist. It
// reports whether the key was inserted.
func (m *ConcurrentMap[K, V]) SetUnique(key K, value V) bool {
	m.lock.Lock()
	defer m.lock.Unlock()

	if m.data == nil {
		m.data = make(map[K]V)
	}
	if _, exists := m.data[key]; exists {
		return false
	}

	m.data[key] = value
	return true
}

// Keys returns a snapshot of all keys in the map.
func (m *ConcurrentMap[K, V]) Keys() []K {
	m.lock.RLock()
	defer m.lock.RUnlock()

	keys := make([]K, 0, len(m.data))
	for key := range m.data {
		keys = append(keys, key)
	}
	return keys
}

// Values returns a snapshot of all values in the map.
func (m *ConcurrentMap[K, V]) Values() []V {
	m.lock.RLock()
	defer m.lock.RUnlock()

	values := make([]V, 0, len(m.data))
	for _, value := range m.data {
		values = append(values, value)
	}
	return values
}

// Iterator returns an iterator over a snapshot of the map. Entries added or
// removed after the call are not visible to the iterator.
func (m *ConcurrentMap[K, V]) Iterator() *ConcurrentMapIterator[K, V] {
	m.lock.RLock()
	defer m.lock.RUnlock()

	entries := make([]concurrentMapEntry[K, V], 0, len(m.data))
	for key, value := range m.data {
		entries = append(entries, concurrentMapEntry[K, V]{key, value})
	}
	return &ConcurrentMapIterator[K, V]{entries: entries}
}

// ConcurrentMapIterator walks over a snapshot of a ConcurrentMap.
type ConcurrentMapIterator[K comparable, V any] struct {
	entries []concurrentMapEntry[K, V]
	index   int
}

// Next returns the next key-value pair. The third return value is false once
// the iterator is exhausted.
func (it *ConcurrentMapIterator[K, V]) Next() (K, V, bool) {
	if it.index >= len(it.entries) {
		var zeroK K
		var zeroV V
		return zeroK, zeroV, false
	}

	entry := it.entries[it.index]
	it.index++
	return entry.key, entry.value, true
}

type concurrentMapEntry[K comparable, V any] struct {
	key   K
	value V
}
