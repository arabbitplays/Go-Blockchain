package blockchain_network

import (
	"encoding/hex"
	"sync"
	"testing"
	"time"
)

type recordedRequest struct {
	address  string
	itemType int
	hash     string
}

type requestRecorder struct {
	lock     sync.Mutex
	requests []recordedRequest
}

func (recorder *requestRecorder) record(address string, itemType int, itemHash []byte) {
	recorder.lock.Lock()
	defer recorder.lock.Unlock()

	recorder.requests = append(recorder.requests, recordedRequest{
		address:  address,
		itemType: itemType,
		hash:     hex.EncodeToString(itemHash),
	})
}

func (recorder *requestRecorder) snapshot() []recordedRequest {
	recorder.lock.Lock()
	defer recorder.lock.Unlock()

	return append([]recordedRequest(nil), recorder.requests...)
}

func TestTransitContainer_AddDeduplicatesAndRequests(t *testing.T) {
	recorder := &requestRecorder{}
	container := NewTransitContainer(recorder.record)
	hash := []byte{1, 2, 3}
	key := hex.EncodeToString(hash)

	container.Add("peer-a", hash)
	container.Add("peer-b", hash)

	item, ok := container.queue.Pop()
	if !ok {
		t.Fatal("expected one queued item")
	}
	if len(item.addresses) != 2 {
		t.Fatalf("expected both addresses on the queued item, got %v", item.addresses)
	}
	if _, ok := container.queue.Pop(); ok {
		t.Fatal("expected duplicate Add to be merged into the queued item")
	}

	container.queue.Push(item)

	container.RequestNext(itemTypeBlock)

	requests := recorder.snapshot()
	if len(requests) != 1 {
		t.Fatalf("expected 1 request, got %d", len(requests))
	}
	if requests[0].itemType != itemTypeBlock {
		t.Fatalf("expected item type %d, got %d", itemTypeBlock, requests[0].itemType)
	}
	if requests[0].hash != key {
		t.Fatalf("expected hash %s, got %s", key, requests[0].hash)
	}
	if !container.inFlightItems.Contains(key) {
		t.Fatal("expected item to be marked in flight")
	}

	// An empty queue must not produce another request.
	container.RequestNext(itemTypeBlock)
	if got := len(recorder.snapshot()); got != 1 {
		t.Fatalf("expected no extra request, got %d", got)
	}
}

func TestTransitContainer_ConfirmReceiveClearsQueuedAndInFlight(t *testing.T) {
	recorder := &requestRecorder{}
	container := NewTransitContainer(recorder.record)
	hash := []byte{4, 5, 6}
	key := hex.EncodeToString(hash)

	// Confirm an item that is still queued.
	container.Add("peer-a", hash)
	container.ConfirmReceive(hash)
	if _, ok := container.queue.Pop(); ok {
		t.Fatal("expected queued item to be removed by ConfirmReceive")
	}

	// Confirm an item that is in flight.
	container.Add("peer-a", hash)
	container.RequestNext(itemTypeTransaction)
	if !container.inFlightItems.Contains(key) {
		t.Fatal("expected item to be in flight")
	}
	container.ConfirmReceive(hash)
	if container.inFlightItems.Contains(key) {
		t.Fatal("expected in-flight item to be removed by ConfirmReceive")
	}
}

func TestTransitContainer_ReinsertExpiredItems(t *testing.T) {
	recorder := &requestRecorder{}
	container := NewTransitContainer(recorder.record)
	hash := []byte{7, 8, 9}
	key := hex.EncodeToString(hash)

	container.Add("peer-a", hash)
	container.Add("peer-b", hash)
	container.RequestNext(itemTypeBlock)

	requests := recorder.snapshot()
	if len(requests) != 1 {
		t.Fatalf("expected 1 request, got %d", len(requests))
	}
	usedAddress := requests[0].address

	// Force the in-flight item to look expired.
	inFlight := container.inFlightItems.Get(key)
	inFlight.timestamp = time.Now().Add(-inFlightTimeout - time.Second)
	container.inFlightItems.Set(key, inFlight)

	container.ReinsertExpiredItems()

	if container.inFlightItems.Contains(key) {
		t.Fatal("expected expired item to be removed from in-flight map")
	}

	item, ok := container.queue.Pop()
	if !ok {
		t.Fatal("expected expired item to be reinserted into the queue")
	}
	if len(item.addresses) != 1 {
		t.Fatalf("expected one remaining address, got %v", item.addresses)
	}
	if item.addresses[0] == usedAddress {
		t.Fatalf("expected failed address %q to be removed", usedAddress)
	}
}

func TestTransitContainer_DropsExpiredItemWithoutAddresses(t *testing.T) {
	recorder := &requestRecorder{}
	container := NewTransitContainer(recorder.record)
	hash := []byte{10}
	key := hex.EncodeToString(hash)

	container.Add("peer-a", hash)
	container.RequestNext(itemTypeBlock)

	inFlight := container.inFlightItems.Get(key)
	inFlight.timestamp = time.Now().Add(-inFlightTimeout - time.Second)
	container.inFlightItems.Set(key, inFlight)

	container.ReinsertExpiredItems()

	if container.inFlightItems.Contains(key) {
		t.Fatal("expected expired item to be removed from in-flight map")
	}
	if _, ok := container.queue.Pop(); ok {
		t.Fatal("expected item without addresses to be dropped")
	}
}
