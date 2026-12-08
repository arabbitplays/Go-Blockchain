package blockchain_network

import (
	"bytes"
	"encoding/hex"
	"log"
	"math/rand/v2"
	"slices"
	"sync"
	"time"

	appsync "example.com/blockchainApp/sync"
)

type GetDataCommand func(string, int, []byte)

type ItemInTransit struct {
	addresses []string
	hash      []byte
}

type ItemInFlight struct {
	usedAddress string
	timestamp   time.Time
	item        *ItemInTransit
}

// TransitContainer tracks items that still need to be fetched, together with
// the peers that announced them. Items are queued until requested and moved to
// an in-flight map while a request is outstanding.
type TransitContainer struct {
	queue          appsync.ConcurrentQueue[*ItemInTransit]
	inFlightItems  appsync.ConcurrentMap[string, ItemInFlight]
	lock           sync.Mutex
	requestCommand GetDataCommand
}

func NewTransitContainer(requestCommand GetDataCommand) *TransitContainer {
	return &TransitContainer{requestCommand: requestCommand}
}

// Add records that address has announced itemHash. If the item is already
// queued, the address is added as a fallback instead of queueing a duplicate.
func (container *TransitContainer) Add(address string, itemHash []byte) {
	key := hex.EncodeToString(itemHash)

	container.lock.Lock()
	defer container.lock.Unlock()

	if container.inFlightItems.Contains(key) {
		inFlight := container.inFlightItems.Get(key)
		inFlight.item.addAddress(address)
		return
	}

	if existing := container.findQueued(itemHash); existing != nil {
		existing.addAddress(address)
		return
	}

	container.queue.Push(&ItemInTransit{
		addresses: []string{address},
		hash:      itemHash,
	})
}

// RequestNext pops the next queued item, picks one of its addresses, marks the
// item as in flight and requests it from that peer.
func (container *TransitContainer) RequestNext(itemType int) {
	container.lock.Lock()

	item, ok := container.queue.Pop()
	if !ok {
		container.lock.Unlock()
		return
	}

	address, ok := item.randomAddress()
	if !ok {
		container.lock.Unlock()
		log.Printf("Dropping transit item %s: no addresses left", hex.EncodeToString(item.hash))
		return
	}

	key := hex.EncodeToString(item.hash)
	container.inFlightItems.Set(key, ItemInFlight{
		usedAddress: address,
		timestamp:   time.Now(),
		item:        item,
	})

	container.lock.Unlock()

	container.requestCommand(address, itemType, item.hash)
}

// ReinsertExpiredItems re-queues in-flight items whose request timed out,
// removing the peer that failed to respond. Items without remaining addresses
// are dropped.
func (container *TransitContainer) ReinsertExpiredItems() {
	container.lock.Lock()
	defer container.lock.Unlock()

	now := time.Now()
	iter := container.inFlightItems.Iterator()
	for {
		key, inFlight, ok := iter.Next()
		if !ok {
			break
		}
		if now.Sub(inFlight.timestamp) < inFlightTimeout {
			continue
		}

		container.inFlightItems.Delete(key)
		inFlight.item.removeAddress(inFlight.usedAddress)

		if len(inFlight.item.addresses) == 0 {
			log.Printf("Dropping transit item %s: no addresses left", key)
			continue
		}

		container.queue.Push(inFlight.item)
	}
}

// ConfirmReceive removes itemHash from both the in-flight map and the queue.
func (container *TransitContainer) ConfirmReceive(itemHash []byte) {
	container.lock.Lock()
	defer container.lock.Unlock()

	container.inFlightItems.Delete(hex.EncodeToString(itemHash))
	container.queue.Delete(func(item *ItemInTransit) bool {
		return bytes.Equal(item.hash, itemHash)
	})
}

func (container *TransitContainer) findQueued(itemHash []byte) *ItemInTransit {
	matches := container.queue.Filter(func(item *ItemInTransit) bool {
		return bytes.Equal(item.hash, itemHash)
	})
	if len(matches) == 0 {
		return nil
	}
	return matches[0]
}

func (item *ItemInTransit) addAddress(address string) {
	if slices.Contains(item.addresses, address) {
		return
	}
	item.addresses = append(item.addresses, address)
}

func (item *ItemInTransit) removeAddress(address string) {
	index := slices.Index(item.addresses, address)
	if index < 0 {
		return
	}
	item.addresses = slices.Delete(item.addresses, index, index+1)
}

func (item *ItemInTransit) randomAddress() (string, bool) {
	if len(item.addresses) == 0 {
		return "", false
	}
	return item.addresses[rand.IntN(len(item.addresses))], true
}

const inFlightTimeout = 60 * time.Second
