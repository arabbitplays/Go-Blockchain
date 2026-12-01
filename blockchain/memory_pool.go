package blockchain

import (
	"encoding/hex"
	"fmt"
)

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
