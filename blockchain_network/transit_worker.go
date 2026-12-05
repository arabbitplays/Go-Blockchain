package blockchain_network

import (
	"time"

	"example.com/blockchainApp/sync"
)

type GetDataCommand func(string, int, []byte)

type ItemInTransit struct {
	address string
	hash    []byte
}

type TransitWorker struct {
	delay                 time.Duration
	blocksInTransit       sync.ConcurrentQueue[ItemInTransit]
	transactionsInTransit sync.ConcurrentQueue[ItemInTransit]
	getDataCommand        GetDataCommand
}

func NewTransitWorker(secondsDelay int, getDataCommand GetDataCommand) *TransitWorker {
	worker := TransitWorker{
		delay:          time.Duration(secondsDelay) * time.Second,
		getDataCommand: getDataCommand,
	}
	return &worker
}

func (worker *TransitWorker) AddBlocks(address string, items [][]byte) {
	for _, hash := range items {
		worker.blocksInTransit.Push(ItemInTransit{address, hash})
	}
}

func (worker *TransitWorker) AddTransactions(address string, items [][]byte) {
	for _, hash := range items {
		worker.transactionsInTransit.Push(ItemInTransit{address, hash})
	}
}

func (worker *TransitWorker) Run() {
	for {
		worker.requestNextBlock()
		worker.requestNextTransaction()
		time.Sleep(worker.delay)
	}
}

func (worker *TransitWorker) requestNextBlock() {
	item, ok := worker.blocksInTransit.Pop()
	if ok == false {
		return
	}

	// TODO load data from different workers
	worker.getDataCommand(item.address, itemTypeBlock, item.hash)
}

func (worker *TransitWorker) requestNextTransaction() {
	item, ok := worker.transactionsInTransit.Pop()
	if ok == false {
		return
	}

	worker.getDataCommand(item.address, itemTypeTransaction, item.hash)
}
