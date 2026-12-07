package blockchain

import (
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
	var lastBlock *Block

	err := bc.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		if b == nil {
			return fmt.Errorf("bucket %q not found", blocksBucket)
		}

		lastHash := b.Get([]byte("l"))
		if len(lastHash) == 0 {
			return errors.New("last block hash not found")
		}

		blockData := b.Get(lastHash)
		if len(blockData) == 0 {
			return fmt.Errorf("block %x not found", lastHash)
		}

		var err error
		lastBlock, err = util.GobDecode[Block](blockData)
		return err
	})
	if err != nil {
		return nil, err
	}

	return lastBlock, nil
}

func (bc *Blockchain) GetHeight() int {
	lastBlock, err := bc.GetLastBlock()
	if err != nil {
		return 0
	}
	return lastBlock.Height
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

func (bc *Blockchain) FindUTXO() []utxo {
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
