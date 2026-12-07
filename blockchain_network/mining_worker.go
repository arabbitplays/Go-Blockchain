package blockchain_network

import (
	"log"
	"time"

	"example.com/blockchainApp/blockchain"
)

type BlockBroadcastCommand func(*blockchain.Block, []string)

type MiningWorker struct {
	delay         time.Duration
	miningAddress string

	blockchain *blockchain.Blockchain
	memPool    *blockchain.MemoryPool

	blockBroadcastCommand BlockBroadcastCommand
}

func NewMiningWorker(secondsDelay int, miningAddress string, bc *blockchain.Blockchain, memPool *blockchain.MemoryPool, broadcastCmd BlockBroadcastCommand) *MiningWorker {
	worker := MiningWorker{
		delay:                 time.Duration(secondsDelay) * time.Second,
		miningAddress:         miningAddress,
		blockchain:            bc,
		memPool:               memPool,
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
	transactions := worker.memPool.GetValidTransactionsForBlock()
	if len(transactions) == 0 {
		return nil, nil
	}

	cbtx := worker.blockchain.NewCoinbaseTX(worker.miningAddress, "")
	transactions = append(transactions, cbtx)
	newBlock, err := worker.blockchain.MineBlock(transactions)
	if err != nil {
		return nil, err
	}

	// TODO bundle these into one transaction or add tip marker to utxo set to achieve better error handling (also in the block command)
	if err := worker.blockchain.AddBlock(newBlock); err != nil {
		return nil, err
	}
	utxo := blockchain.NewUTXOSet(worker.blockchain)
	if err := utxo.Update(newBlock); err != nil {
		return nil, err
	}

	for _, tx := range transactions {
		worker.memPool.Remove(tx.ID)
	}

	return newBlock, nil
}
