package blockchain

import (
	"log"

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

func (iter *Iterator) Next() *Block {
	var block *Block

	_ = iter.db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		encodedBlock := b.Get(iter.currentHash)

		var err error
		block, err = util.GobDecode[Block](encodedBlock)
		if err != nil {
			log.Panic(err)
		}

		return nil
	})

	iter.currentHash = block.PrevBlockHash

	return block
}
