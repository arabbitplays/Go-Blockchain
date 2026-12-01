package blockchain

import (
	"encoding/hex"
	"fmt"
)

const minTransactionsPerBlock = 2

type MemoryPool struct {
	transactions map[string]*Transaction
}

func NewMemoryPool() *MemoryPool {
	transactions := make(map[string]*Transaction)
	return &MemoryPool{transactions}
}

func (memPool *MemoryPool) Contains(txID []byte) bool {
	return memPool.transactions[hex.EncodeToString(txID)] != nil
}

func (memPool *MemoryPool) Get(txID []byte) (*Transaction, error) {
	if memPool.Contains(txID) == false {
		return nil, fmt.Errorf("Transaction %s not found in memory pool", hex.EncodeToString(txID))
	}
	return memPool.transactions[hex.EncodeToString(txID)], nil
}

func (memPool *MemoryPool) Add(tx *Transaction) {
	txID := hex.EncodeToString(tx.ID)
	memPool.transactions[txID] = tx
}

func (memPool *MemoryPool) Remove(txID []byte) {
	delete(memPool.transactions, hex.EncodeToString(txID))
}

func (memPool *MemoryPool) HasEnoughForBlock() bool {
	return len(memPool.transactions) >= minTransactionsPerBlock
}

func (memPool *MemoryPool) GetValidTransactionsForBlock(bc *Blockchain) []*Transaction {
	var validTransactions []*Transaction
	for _, tx := range memPool.transactions {
		if tx.Verify(bc.FindReferencedTransactions(tx)) == true {
			validTransactions = append(validTransactions, tx)
		}
	}
	return validTransactions
}
