package blockchain

import (
	"github.com/boltdb/bolt"
)

type Ledger struct {
	Blockchain *Blockchain
	utxoSet    *UTXOSet
	MemoryPool *MemoryPool
}

func NewLedger(bc *Blockchain) *Ledger {
	utxoSet := NewUTXOSet(bc)
	memPool := NewMemoryPool(bc, utxoSet)
	ledger := Ledger{bc, utxoSet, memPool}
	return &ledger
}

func (ledger *Ledger) AcceptBlock(block *Block) error {
	var newTip bool
	var err error

	err = ledger.Blockchain.db.Update(func(tx *bolt.Tx) error {
		newTip, err = ledger.Blockchain.putBlock(tx, block)
		if err != nil {
			return err
		}

		if newTip {
			err = ledger.utxoSet.update(tx, block)
			if err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return err
	}

	if newTip {
		ledger.Blockchain.tip = append([]byte(nil), block.Hash...)
		ledger.Blockchain.tipHeight = block.Height

		// TODO make this part of mem pool
		for _, tx := range block.Transactions {
			ledger.MemoryPool.Remove(tx.ID)
		}
	}

	return nil
}

func (ledger *Ledger) ReindexUTXO() error {
	return ledger.utxoSet.Reindex()
}

func (ledger *Ledger) FindUnspentOutputs(publicKeyHash []byte) ([]TXOutput, error) {
	return ledger.utxoSet.FindUnspentOutputs(publicKeyHash)
}
