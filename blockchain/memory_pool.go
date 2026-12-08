package blockchain

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"log"

	"example.com/blockchainApp/sync"
)

type MemoryPool struct {
	bc           *Blockchain
	utxoSet      *utxoSet
	transactions sync.ConcurrentQueue[*Transaction]
}

func newMemoryPool(bc *Blockchain, utxoSet *utxoSet) *MemoryPool {
	return &MemoryPool{bc: bc, utxoSet: utxoSet}
}

func (memPool *MemoryPool) Contains(txID []byte) bool {
	tx, _ := memPool.Get(txID)
	return tx != nil
}

func (memPool *MemoryPool) Get(txID []byte) (*Transaction, error) {
	filteredTx := memPool.transactions.Filter(func(x *Transaction) bool {
		return bytes.Equal(txID, x.ID)
	})

	if len(filteredTx) > 1 {
		log.Panic("Deduplication of memory pool failed")
	}
	if len(filteredTx) == 0 {
		return nil, fmt.Errorf("Transaction %s not found in memory pool", hex.EncodeToString(txID))
	}
	return filteredTx[0], nil
}

func (memPool *MemoryPool) Add(tx *Transaction) {
	memPool.transactions.PushUnique(tx, func(a, b *Transaction) bool {
		return bytes.Equal(a.ID, b.ID)
	})
}

func (memPool *MemoryPool) Remove(txID []byte) {
	memPool.transactions.Delete(func(x *Transaction) bool {
		return bytes.Equal(txID, x.ID)
	})
}

func (memPool *MemoryPool) GetValidTransactionsForBlock() []*Transaction {
	memPool.removeInvalidTransactions()

	var pickedTransactions []*Transaction
	spentOutputs := make(map[string]struct{})

Transactions:
	for tx := range memPool.transactions.Iterator() {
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
	memPool.transactions.Delete(func(tx *Transaction) bool {
		return IsCoinbaseTX(tx) || !memPool.bc.VerifyTransaction(tx)
	})
}
