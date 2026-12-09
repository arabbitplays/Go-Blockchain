package node

import (
	"log"
	"time"

	"example.com/blockchainApp/blockchain"
)

type BlockBroadcastCommand func(*blockchain.Block, []string)

type MiningWorker struct {
	delay         time.Duration
	miningAddress blockchain.BlockchainAddress

	ledger *blockchain.Ledger

	blockBroadcastCommand BlockBroadcastCommand
}

func NewMiningWorker(secondsDelay int, miningAddress blockchain.BlockchainAddress, ledger *blockchain.Ledger, broadcastCmd BlockBroadcastCommand) *MiningWorker {
	worker := MiningWorker{
		delay:                 time.Duration(secondsDelay) * time.Second,
		miningAddress:         miningAddress,
		ledger:                ledger,
		blockBroadcastCommand: broadcastCmd,
	}
	return &worker
}

func (worker *MiningWorker) Run() {
	for {
		block, err := worker.mineTransactionsInMemPool()
		if err != nil {
			log.Printf("Mining worker: %v", err)
		}

		if block != nil {
			worker.blockBroadcastCommand(block, []string{})
		}

		time.Sleep(worker.delay)
	}
}

func (worker *MiningWorker) mineTransactionsInMemPool() (*blockchain.Block, error) {
	transactions := worker.ledger.MemoryPool.GetValidTransactionsForBlock()
	if len(transactions) == 0 {
		return nil, nil
	}

	cbtx, err := worker.ledger.Blockchain.NewCoinbaseTX(worker.miningAddress, "")
	if err != nil {
		return nil, err
	}
	transactions = append(transactions, cbtx)
	newBlock, err := worker.ledger.Blockchain.MineBlock(transactions)
	if err != nil {
		return nil, err
	}

	err = worker.ledger.AcceptBlock(newBlock)
	if err != nil {
		return nil, err
	}

	return newBlock, nil
}
