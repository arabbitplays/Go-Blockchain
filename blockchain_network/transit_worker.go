package blockchain_network

import "time"

type TransitWorker struct {
	delay     time.Duration
	itemType  int
	container *TransitContainer
}

func NewTransitWorker(secondsDelay int, itemType int, getDataCommand GetDataCommand) *TransitWorker {
	return &TransitWorker{
		delay:     time.Duration(secondsDelay) * time.Second,
		itemType:  itemType,
		container: NewTransitContainer(getDataCommand),
	}
}

// Add queues items announced by address, skipping ones already known.
func (worker *TransitWorker) Add(address string, items [][]byte) {
	for _, item := range items {
		worker.container.Add(address, item)
	}
}

// Confirm marks an item as received so it is no longer requested.
func (worker *TransitWorker) Confirm(itemHash []byte) {
	worker.container.ConfirmReceive(itemHash)
}

func (worker *TransitWorker) Run() {
	for {
		worker.container.ReinsertExpiredItems()
		worker.container.RequestNext(worker.itemType)
		time.Sleep(worker.delay)
	}
}
