package blockchain

import (
	"fmt"

	"example.com/blockchainApp/util"
	"github.com/boltdb/bolt"
)

type Iterator struct {
	currentHash []byte
	db          *bolt.DB
}

func (bc *Blockchain) Iterator() *Iterator {
	tipHash, _ := bc.tip()
	return &Iterator{tipHash, bc.db}
}

func (iter *Iterator) Next() (*Block, error) {
	if len(iter.currentHash) == 0 {
		return nil, ErrBlockNotFound
	}

	var block *Block
	err := iter.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		if b == nil {
			return fmt.Errorf("%s: %w", blocksBucket, ErrBucketNotFound)
		}
		encodedBlock := b.Get(iter.currentHash)
		if len(encodedBlock) == 0 {
			return fmt.Errorf("%x: %w", iter.currentHash, ErrBlockNotFound)
		}

		decoded, err := util.GobDecode[Block](encodedBlock)
		if err != nil {
			return err
		}
		block = decoded
		return nil
	})
	if err != nil {
		return nil, err
	}

	iter.currentHash = block.PrevBlockHash
	return block, nil
}
