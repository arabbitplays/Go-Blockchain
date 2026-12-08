package blockchain

import (
	"github.com/boltdb/bolt"
)

type Ledger struct {
	Blockchain *Blockchain
	utxoSet    *utxoSet
	MemoryPool *MemoryPool
}

func NewLedger(bc *Blockchain) *Ledger {
	utxoSet := newUTXOSet(bc)
	memPool := newMemoryPool(bc, utxoSet)
	ledger := Ledger{bc, utxoSet, memPool}
	return &ledger
}

func (ledger *Ledger) AcceptBlock(block *Block) error {
	blockchain := ledger.Blockchain

	blockchain.acceptLock.Lock()
	defer blockchain.acceptLock.Unlock()

	var newTip bool
	var err error

	err = blockchain.db.Update(func(tx *bolt.Tx) error {
		newTip, err = blockchain.putBlock(tx, block)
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
		blockchain.storeTip(block.Hash, block.Height)

		// TODO make this part of mem pool
		for _, tx := range block.Transactions {
			ledger.MemoryPool.Remove(tx.ID)
		}
	}

	return nil
}

func (ledger *Ledger) ReindexUTXO() error {
	return ledger.utxoSet.reindex()
}

func (ledger *Ledger) FindUnspentOutputs(publicKeyHash []byte) ([]TXOutput, error) {
	return ledger.utxoSet.findUnspentOutputs(publicKeyHash)
}
