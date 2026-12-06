package blockchain

import (
	"encoding/hex"
	"fmt"
)

const minTransactionsPerBlock = 1

type MemoryPool struct {
	bc           *Blockchain
	utxoSet      *UTXOSet
	transactions map[string]*Transaction
}

func NewMemoryPool(bc *Blockchain, utxo_set *UTXOSet) *MemoryPool {
	transactions := make(map[string]*Transaction)
	return &MemoryPool{bc, utxo_set, transactions}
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

func (memPool *MemoryPool) GetValidTransactionsForBlock() []*Transaction {
	memPool.removeInvalidTransactions()

	var pickedTransactions []*Transaction
	spentOutputs := make(map[string]struct{})

Transactions:
	for _, tx := range memPool.transactions {
		spentOutputsOfTx := make(map[string]struct{})
		for _, in := range tx.Vin {
			key := encodeUTXOKey(in.TxID, in.Vout)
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

		for _, in := range tx.Vin {
			key := encodeUTXOKey(in.TxID, in.Vout)
			encodedKey := hex.EncodeToString(key)
			spentOutputs[encodedKey] = struct{}{}
		}
	}

	if len(pickedTransactions) < minTransactionsPerBlock {
		return []*Transaction{}
	}

	return pickedTransactions
}

func (memPool *MemoryPool) removeInvalidTransactions() {
	for txID, tx := range memPool.transactions {
		if IsCoinbaseTX(tx) ||
			memPool.bc.VerifyTransaction(tx) == false {

			delete(memPool.transactions, txID)
		}
	}
}
