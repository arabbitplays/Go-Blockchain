package blockchain

import (
	"encoding/hex"
	"fmt"

	"example.com/blockchainApp/sync"
)

type MemoryPool struct {
	bc           *Blockchain
	utxoSet      *utxoSet
	transactions sync.ConcurrentMap[string, *Transaction]
}

func NewMemoryPool(bc *Blockchain, utxoSet *utxoSet) *MemoryPool {
	return &MemoryPool{bc: bc, utxoSet: utxoSet}
}

func (memPool *MemoryPool) Contains(txID []byte) bool {
	return memPool.transactions.Contains(hex.EncodeToString(txID))
}

func (memPool *MemoryPool) Get(txID []byte) (*Transaction, error) {
	if memPool.Contains(txID) == false {
		return nil, fmt.Errorf("Transaction %s not found in memory pool", hex.EncodeToString(txID))
	}
	return memPool.transactions.Get(hex.EncodeToString(txID)), nil
}

func (memPool *MemoryPool) Add(tx *Transaction) {
	txID := hex.EncodeToString(tx.ID)
	memPool.transactions.Set(txID, tx)
}

func (memPool *MemoryPool) Remove(txID []byte) {
	memPool.transactions.Delete(hex.EncodeToString(txID))
}

func (memPool *MemoryPool) GetValidTransactionsForBlock() []*Transaction {
	memPool.removeInvalidTransactions()

	var pickedTransactions []*Transaction
	spentOutputs := make(map[string]struct{})

Transactions:
	for _, tx := range memPool.transactions.Values() {
		spentOutputsOfTx := make(map[string]struct{})
		for _, in := range tx.Inputs {
			key, err := encodeUTXOKey(in.TxID, in.Vout)
			if err != nil {
				continue Transactions
			}
			encodedKey := hex.EncodeToString(key)

			if _, seen := spentOutputs[encodedKey]; seen {
				continue Transactions
			}

			if _, seen := spentOutputsOfTx[encodedKey]; seen {
				continue Transactions
			}

			spentOutputsOfTx[encodedKey] = struct{}{}
		}

		pickedTransactions = append(pickedTransactions, tx)

		for _, in := range tx.Inputs {
			key, _ := encodeUTXOKey(in.TxID, in.Vout)
			encodedKey := hex.EncodeToString(key)
			spentOutputs[encodedKey] = struct{}{}
		}
	}

	if len(pickedTransactions) < memPool.bc.options.MinTransactionsPerBlock {
		return []*Transaction{}
	}

	return pickedTransactions
}

func (memPool *MemoryPool) removeInvalidTransactions() {
	iter := memPool.transactions.Iterator()

	for {
		txID, tx, ok := iter.Next()
		if ok == false {
			break
		}

		if IsCoinbaseTX(tx) ||
			memPool.bc.VerifyTransaction(tx) == false {

			memPool.transactions.Delete(txID)
		}
	}
}
