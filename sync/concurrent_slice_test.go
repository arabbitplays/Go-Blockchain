package sync

import (
	"reflect"
	"sync"
	"testing"
)

func TestConcurrentSlice_ZeroValue(t *testing.T) {
	var s ConcurrentSlice[int]

	if got := s.Size(); got != 0 {
		t.Fatalf("expected initial size 0, got %d", got)
	}
	if got, ok := s.Get(0); ok || got != 0 {
		t.Fatalf("expected empty Get(0) -> (0, false), got (%v, %v)", got, ok)
	}

	if s.Contains(1) {
		t.Fatal("expected empty slice to not contain 1")
	}

	snapshot := s.Snapshot()
	if snapshot == nil || len(snapshot) != 0 {
		t.Fatalf("expected non-nil empty snapshot, got %#v", snapshot)
	}
}

func TestConcurrentSlice_AppendAndGet(t *testing.T) {
	var s ConcurrentSlice[int]

	s.Append(10)
	s.Append(20, 30, 40)

	if got := s.Size(); got != 4 {
		t.Fatalf("expected size 4, got %d", got)
	}

	// Get(0) reads the first element without removing it.
	if got, ok := s.Get(0); !ok || got != 10 {
		t.Fatalf("Get(0) = (%d, %v), want (10, true)", got, ok)
	}

	for index, want := range []int{10, 20, 30, 40} {
		got, ok := s.Get(index)
		if !ok || got != want {
			t.Fatalf("Get(%d) = (%d, %v), want (%d, true)", index, got, ok, want)
		}
	}

	if _, ok := s.Get(-1); ok {
		t.Fatal("expected Get(-1) to fail")
	}
	if _, ok := s.Get(4); ok {
		t.Fatal("expected Get(4) to fail")
	}
}

func TestConcurrentSlice_AppendUnique(t *testing.T) {
	var s ConcurrentSlice[string]

	s.Append("localhost:3000")

	added := s.AppendUnique("localhost:3001", "localhost:3000", "localhost:3001", "localhost:3002")
	wantAdded := []string{"localhost:3001", "localhost:3002"}
	if !reflect.DeepEqual(added, wantAdded) {
		t.Fatalf("AppendUnique() = %v, want %v", added, wantAdded)
	}

	if added := s.AppendUnique("localhost:3000"); len(added) != 0 {
		t.Fatalf("AppendUnique(known) = %v, want no inserted elements", added)
	}
	if added := s.AppendUnique(); len(added) != 0 {
		t.Fatalf("AppendUnique() = %v, want no inserted elements", added)
	}

	want := []string{"localhost:3000", "localhost:3001", "localhost:3002"}
	if got := s.Snapshot(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Snapshot() = %v, want %v", got, want)
	}

	if !s.Contains("localhost:3002") {
		t.Fatal("expected slice to contain localhost:3002")
	}
	if s.Contains("localhost:3999") {
		t.Fatal("expected slice to not contain localhost:3999")
	}
}

func TestConcurrentSlice_AppendUniqueClaimsOnce(t *testing.T) {
	const goroutines = 32

	var s ConcurrentSlice[string]
	results := make(chan []string, goroutines)
	var wg sync.WaitGroup

	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func() {
			defer wg.Done()
			results <- s.AppendUnique("node")
		}()
	}

	wg.Wait()
	close(results)

	claims := 0
	for added := range results {
		switch len(added) {
		case 0:
		case 1:
			if added[0] != "node" {
				t.Fatalf("AppendUnique() claimed %q, want %q", added[0], "node")
			}
			claims++
		default:
			t.Fatalf("AppendUnique() returned %v, want at most one element", added)
		}
	}

	if claims != 1 {
		t.Fatalf("address was claimed %d times, want exactly 1", claims)
	}
	if got := s.Size(); got != 1 {
		t.Fatalf("expected size 1, got %d", got)
	}
}

func TestConcurrentSlice_SnapshotIsCopy(t *testing.T) {
	var s ConcurrentSlice[int]
	s.Append(1, 2, 3)

	snapshot := s.Snapshot()
	snapshot[0] = 99

	if got, _ := s.Get(0); got != 1 {
		t.Fatalf("mutating the snapshot changed the slice: got %d, want 1", got)
	}
}

func TestConcurrentSlice_Delete(t *testing.T) {
	var s ConcurrentSlice[int]
	s.Append(1, 2, 3, 4, 5, 6)

	s.Delete(func(v int) bool { return v%2 == 0 })

	want := []int{1, 3, 5}
	if got := s.Snapshot(); !reflect.DeepEqual(got, want) {
		t.Fatalf("after Delete evens: Snapshot() = %v, want %v", got, want)
	}
	if got := s.Size(); got != len(want) {
		t.Fatalf("after Delete evens: Size() = %d, want %d", got, len(want))
	}

	// no matches is a no-op
	s.Delete(func(v int) bool { return v > 100 })
	if got := s.Snapshot(); !reflect.DeepEqual(got, want) {
		t.Fatalf("after no-op Delete: Snapshot() = %v, want %v", got, want)
	}

	// delete all matches
	s.Delete(func(v int) bool { return true })
	if got := s.Size(); got != 0 {
		t.Fatalf("after deleting all: Size() = %d, want 0", got)
	}
	if got := s.Snapshot(); !reflect.DeepEqual(got, []int{}) {
		t.Fatalf("after deleting all: Snapshot() = %v, want []", got)
	}

	// slice remains usable after delete-all
	s.Append(7)
	if got := s.Snapshot(); !reflect.DeepEqual(got, []int{7}) {
		t.Fatalf("after reusing deleted slice: Snapshot() = %v, want [7]", got)
	}
}

func TestConcurrentSlice_DeleteEmpty(t *testing.T) {
	var s ConcurrentSlice[int]
	s.Delete(func(v int) bool { return true })
	if got := s.Size(); got != 0 {
		t.Fatalf("Delete on empty slice: Size() = %d, want 0", got)
	}
}

func TestConcurrentSlice_Clear(t *testing.T) {
	var s ConcurrentSlice[int]

	// Clearing an empty slice is a no-op.
	s.Clear()
	if got := s.Size(); got != 0 {
		t.Fatalf("Clear on empty slice: expected size 0, got %d", got)
	}
	if _, ok := s.Get(0); ok {
		t.Fatal("Clear on empty slice: expected Get(0) to fail")
	}

	s.Append(1, 2, 3)
	s.Clear()

	if got := s.Size(); got != 0 {
		t.Fatalf("after Clear: expected size 0, got %d", got)
	}
	if _, ok := s.Get(0); ok {
		t.Fatal("after Clear: expected Get(0) to fail")
	}

	// The slice must remain usable after Clear.
	s.Append(7, 8)
	if got := s.Snapshot(); !reflect.DeepEqual(got, []int{7, 8}) {
		t.Fatalf("after reusing cleared slice: Snapshot() = %v, want [7 8]", got)
	}
}

func TestConcurrentSlice_ConcurrentAppendAndRead(t *testing.T) {
	const (
		writers = 8
		perWrit = 500
		readers = 8
	)
	total := writers * perWrit

	var s ConcurrentSlice[int]
	var writerWG sync.WaitGroup
	var readerWG sync.WaitGroup
	doneCh := make(chan struct{})

	writerWG.Add(writers)
	for writer := 0; writer < writers; writer++ {
		go func(writerID int) {
			defer writerWG.Done()
			base := writerID * perWrit
			for i := 0; i < perWrit; i++ {
				s.Append(base + i)
				s.AppendUnique(base + i)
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

				s.Size()
				s.Contains(0)
				s.Get(0)
				_ = s.Snapshot()
			}
		}()
	}

	writerWG.Wait()
	close(doneCh)
	readerWG.Wait()

	if got := s.Size(); got != total {
		t.Fatalf("expected size %d after concurrent appends, got %d", total, got)
	}

	seen := make([]bool, total)
	for _, value := range s.Snapshot() {
		if value < 0 || value >= total {
			t.Fatalf("found out-of-range value %d", value)
		}
		if seen[value] {
			t.Fatalf("found duplicate value %d", value)
		}
		seen[value] = true
	}
}
