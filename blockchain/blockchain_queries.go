package blockchain

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"

	"example.com/blockchainApp/util"
	"github.com/boltdb/bolt"
)

func (bc *Blockchain) GetBlock(hash []byte) (*Block, error) {
	var block *Block

	err := bc.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		if b == nil {
			return fmt.Errorf("bucket %q not found", blocksBucket)
		}

		blockData := b.Get(hash)
		if len(blockData) == 0 {
			return fmt.Errorf("block %x not found", hash)
		}

		var err error
		block, err = util.GobDecode[Block](blockData)
		return err
	})
	if err != nil {
		return nil, err
	}

	return block, nil
}

func (bc *Blockchain) GetLastBlock() (*Block, error) {
	lastHash, _ := bc.tip()
	if len(lastHash) == 0 {
		return nil, errors.New("last block hash not found")
	}

	return bc.GetBlock(lastHash)
}

func (bc *Blockchain) GetHeight() int {
	_, height := bc.tip()
	return height
}

func (bc *Blockchain) GetBlockHashes() [][]byte {
	var hashes [][]byte

	iterator := bc.Iterator()
	for {
		block := iterator.Next()
		hashes = append(hashes, block.Hash)

		if len(block.PrevBlockHash) == 0 {
			break
		}
	}

	return hashes
}

func (bc *Blockchain) findUTXO() []utxo {
	iter := bc.Iterator()

	var utxos []utxo
	spentTXOs := make(map[string][]int)

	for {
		block := iter.Next()

		for _, tx := range block.Transactions {
			txID := hex.EncodeToString(tx.ID)

		Outputs:
			for outIdx, out := range tx.Outputs {
				if spentTXOs[txID] != nil {
					for _, spentOut := range spentTXOs[txID] {
						if spentOut == outIdx {
							continue Outputs
						}
					}
				}

				utxo := utxo{tx.ID, outIdx, out}
				utxos = append(utxos, utxo)
			}

			if IsCoinbaseTX(tx) == false {
				for _, in := range tx.Inputs {
					inTxID := hex.EncodeToString(in.TxID)
					spentTXOs[inTxID] = append(spentTXOs[inTxID], in.Vout)
				}
			}
		}

		if len(block.PrevBlockHash) == 0 {
			break
		}
	}

	return utxos
}

func (bc *Blockchain) findReferencedTransactions(tx *Transaction) map[string]Transaction {
	prevTXs := make(map[string]Transaction)

	for _, in := range tx.Inputs {
		refTX, err := bc.findTransaction(in.TxID)
		if err != nil {
			// leave it out, consumers must decide, how to handle missing transactions
			continue
		}
		prevTXs[hex.EncodeToString(refTX.ID)] = refTX
	}

	return prevTXs
}

func (bc *Blockchain) findTransaction(ID []byte) (Transaction, error) {
	iter := bc.Iterator()

	for {
		block := iter.Next()

		for _, tx := range block.Transactions {
			if bytes.Equal(tx.ID, ID) {
				return *tx, nil
			}
		}

		if len(block.PrevBlockHash) == 0 {
			break
		}
	}

	return Transaction{}, errors.New("Transaction is not found")
}
