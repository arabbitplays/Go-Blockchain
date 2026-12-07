package sync

import (
	"reflect"
	"sync"
	"testing"
)

func TestConcurrentMap_ZeroValue(t *testing.T) {
	var m ConcurrentMap[string, int]

	if got := m.Get("missing"); got != 0 {
		t.Fatalf("Get(missing) = %d, want 0", got)
	}
	if m.Contains("missing") {
		t.Fatal("empty map should not contain missing key")
	}
	if !m.SetUnique("first", 1) {
		t.Fatal("SetUnique on empty map should insert")
	}
	if got := m.Get("first"); got != 1 {
		t.Fatalf("Get(first) = %d, want 1", got)
	}

	keys := m.Keys()
	if !reflect.DeepEqual(keys, []string{"first"}) {
		t.Fatalf("Keys() = %v, want [first]", keys)
	}
	values := m.Values()
	if !reflect.DeepEqual(values, []int{1}) {
		t.Fatalf("Values() = %v, want [1]", values)
	}
}

func TestConcurrentMap_SetGetContains(t *testing.T) {
	var m ConcurrentMap[string, int]

	m.Set("one", 1)
	m.Set("two", 2)

	if got := m.Get("one"); got != 1 {
		t.Fatalf("Get(one) = %d, want 1", got)
	}
	if !m.Contains("two") {
		t.Fatal("Contains(two) = false, want true")
	}
	if m.Contains("missing") {
		t.Fatal("Contains(missing) = true, want false")
	}

	// Set replaces an existing value.
	m.Set("one", 10)
	if got := m.Get("one"); got != 10 {
		t.Fatalf("Get(one) after overwrite = %d, want 10", got)
	}
	if !m.Contains("one") {
		t.Fatal("Contains(one) = false after overwrite, want true")
	}
}

func TestConcurrentMap_Delete(t *testing.T) {
	var m ConcurrentMap[string, int]

	// Deleting from an empty map is a no-op.
	m.Delete("missing")

	m.Set("one", 1)
	m.Set("two", 2)
	m.Delete("one")

	if m.Contains("one") {
		t.Fatal("Contains(one) = true after Delete, want false")
	}
	if got := m.Get("one"); got != 0 {
		t.Fatalf("Get(one) after Delete = %d, want 0", got)
	}
	if !m.Contains("two") {
		t.Fatal("Delete removed the wrong key")
	}

	m.Delete("two")
	if len(m.Keys()) != 0 {
		t.Fatalf("Keys() = %v after deleting all keys, want empty", m.Keys())
	}
}

func TestConcurrentMap_SetUnique(t *testing.T) {
	var m ConcurrentMap[string, int]

	if !m.SetUnique("one", 1) {
		t.Fatal("SetUnique(one) = false, want true for a new key")
	}
	if m.SetUnique("one", 2) {
		t.Fatal("SetUnique(one) = true, want false for an existing key")
	}
	if got := m.Get("one"); got != 1 {
		t.Fatalf("SetUnique overwrote existing value: Get(one) = %d, want 1", got)
	}
	if !m.SetUnique("two", 2) {
		t.Fatal("SetUnique(two) = false, want true for a new key")
	}
}

func TestConcurrentMap_KeysAndValues(t *testing.T) {
	var m ConcurrentMap[string, int]
	want := map[string]int{"one": 1, "two": 2, "three": 3}

	for key, value := range want {
		m.Set(key, value)
	}

	gotKeys := make(map[string]bool, len(want))
	for _, key := range m.Keys() {
		gotKeys[key] = true
	}
	if len(gotKeys) != len(want) {
		t.Fatalf("Keys() returned %d distinct keys, want %d", len(gotKeys), len(want))
	}
	for key := range want {
		if !gotKeys[key] {
			t.Fatalf("Keys() missing %q", key)
		}
	}

	gotValues := make(map[int]bool, len(want))
	for _, value := range m.Values() {
		gotValues[value] = true
	}
	if len(gotValues) != len(want) {
		t.Fatalf("Values() returned %d distinct values, want %d", len(gotValues), len(want))
	}
	for _, value := range want {
		if !gotValues[value] {
			t.Fatalf("Values() missing %d", value)
		}
	}
}

func TestConcurrentMap_IteratorUsesSnapshot(t *testing.T) {
	var m ConcurrentMap[int, string]
	m.Set(1, "one")
	m.Set(2, "two")

	iterator := m.Iterator()
	m.Set(3, "three")

	got := make(map[int]string)
	for key, value, ok := iterator.Next(); ok; key, value, ok = iterator.Next() {
		got[key] = value
	}

	want := map[int]string{1: "one", 2: "two"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("iterator returned %v, want snapshot %v", got, want)
	}
	if key, value, ok := iterator.Next(); ok || key != 0 || value != "" {
		t.Fatalf("exhausted iterator returned (%d, %q, %v), want (0, \"\", false)", key, value, ok)
	}
}

func TestConcurrentMap_SetUniqueClaimsOnce(t *testing.T) {
	const goroutines = 32

	var m ConcurrentMap[string, int]
	results := make(chan bool, goroutines)
	var wg sync.WaitGroup

	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func(value int) {
			defer wg.Done()
			results <- m.SetUnique("shared", value)
		}(i)
	}

	wg.Wait()
	close(results)

	claims := 0
	for inserted := range results {
		if inserted {
			claims++
		}
	}

	if claims != 1 {
		t.Fatalf("key was claimed %d times, want exactly 1", claims)
	}
	if got := m.Get("shared"); got < 0 || got >= goroutines {
		t.Fatalf("Get(shared) = %d, want a value from one of the writers", got)
	}
}

func TestConcurrentMap_ConcurrentReadAndWrite(t *testing.T) {
	const (
		writers = 8
		perWrit = 500
		readers = 8
	)
	total := writers * perWrit

	var m ConcurrentMap[int, int]
	var writerWG sync.WaitGroup
	var readerWG sync.WaitGroup
	doneCh := make(chan struct{})

	writerWG.Add(writers)
	for writer := 0; writer < writers; writer++ {
		go func(writerID int) {
			defer writerWG.Done()
			base := writerID * perWrit
			for i := 0; i < perWrit; i++ {
				key := base + i
				m.Set(key, key)
				m.SetUnique(key, key)
			}
		}(writer)
	}

	readerWG.Add(readers)
	for reader := 0; reader < readers; reader++ {
		go func() {
			defer readerWG.Done()
			for {
				select {
				case <-doneCh:
					return
				default:
				}

				m.Contains(0)
				m.Get(0)
				_ = m.Keys()
				_ = m.Values()
				_ = m.Iterator()
			}
		}()
	}

	writerWG.Wait()
	close(doneCh)
	readerWG.Wait()

	keys := m.Keys()
	if len(keys) != total {
		t.Fatalf("Keys() returned %d keys, want %d", len(keys), total)
	}

	seen := make([]bool, total)
	for _, key := range keys {
		if key < 0 || key >= total {
			t.Fatalf("found out-of-range key %d", key)
		}
		if seen[key] {
			t.Fatalf("found duplicate key %d", key)
		}
		seen[key] = true
	}
}
