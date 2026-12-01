package blockchain

import (
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/boltdb/bolt"
)

type Blockchain struct {
	tip []byte
	db  *bolt.DB
}

const dbFile = "blockchain_%s.db"
const blocksBucket = "blocks"
const genesisCoinbaseData = "Didicado mi cariña, mi esperanza y mi estrella"

func (bc *Blockchain) MineBlock(transactions []*Transaction) (*Block, error) {
	for _, tx := range transactions {
		if tx.Verify(bc.FindReferencedTransactions(tx)) == false {
			log.Panic("Transaction has invalid signature")
		}
	}

	lastBlock, err := bc.getLastBlock()
	if err != nil {
		return nil, err
	}

	newBlock := NewBlock(transactions, lastBlock.Hash, lastBlock.Height+1)
	return newBlock, nil
}

func (bc *Blockchain) AddBlock(newBlock *Block) error {
	err := bc.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		encodedBlock, _ := newBlock.Serialize()
		err := b.Put(newBlock.Hash, encodedBlock)
		if err != nil {
			return err
		}

		err = b.Put([]byte("l"), newBlock.Hash)
		if err != nil {
			return err
		}

		bc.tip = newBlock.Hash

		return nil
	})
	return err
}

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
		block, err = DeserializeBlock(blockData)
		return err
	})
	if err != nil {
		return nil, err
	}

	return block, nil
}

func (bc *Blockchain) getLastBlock() (*Block, error) {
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
		lastBlock, err = DeserializeBlock(blockData)
		return err
	})
	if err != nil {
		return nil, err
	}

	return lastBlock, nil
}

func newGenesisBlock(address string) *Block {
	coinbase := NewCoinbaseTX(address, genesisCoinbaseData)
	return NewBlock([]*Transaction{coinbase}, []byte{}, 0)
}

func Create(nodeID string, address string) *Blockchain {
	dbFile := fmt.Sprintf(dbFile, nodeID)
	if dbExists(dbFile) {
		fmt.Println("Blockchain already exists!")
		os.Exit(1)
	}

	db, err := bolt.Open(dbFile, 0600, nil)
	if err != nil {
		log.Panic(err)
	}

	var tip []byte

	genesis := newGenesisBlock(address)

	err = db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucket([]byte(blocksBucket))
		if err != nil {
			log.Panic(err)
		}

		encodedBlock, _ := genesis.Serialize()
		err = b.Put(genesis.Hash, encodedBlock)
		if err != nil {
			log.Panic(err)
		}

		err = b.Put([]byte("l"), genesis.Hash)
		if err != nil {
			log.Panic(err)
		}

		tip = genesis.Hash

		return nil
	})
	if err != nil {
		log.Panic(err)
	}

	bc := Blockchain{tip, db}

	utxoSet := NewUTXOSet(&bc)
	utxoSet.Reindex()

	return &bc
}

func Open(nodeID string) *Blockchain {
	dbFile := fmt.Sprintf(dbFile, nodeID)
	if dbExists(dbFile) == false {
		fmt.Println("Blockchain does not exist, create one first!")
		os.Exit(1)
	}

	db, err := bolt.Open(dbFile, 0600, nil)
	if err != nil {
		log.Panic(err)
	}

	var tip []byte

	err = db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		tip = b.Get([]byte("l"))

		return nil
	})
	if err != nil {
		log.Panic(err)
	}

	bc := Blockchain{tip, db}

	return &bc
}

func (bc *Blockchain) Close() {
	bc.db.Close()
}

func Destroy(nodeID string) {
	filename := fmt.Sprintf(dbFile, nodeID)
	os.Remove(filename)
}

func dbExists(dbFile string) bool {
	if _, err := os.Stat(dbFile); os.IsNotExist(err) {
		return false
	}
	return true
}

func (bc *Blockchain) GetHeight() int {
	lastBlock, err := bc.getLastBlock()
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

func (bc *Blockchain) FindUTXO() map[string]TXOutputs {
	iter := bc.Iterator()

	utxo := make(map[string]TXOutputs)
	spentTXOs := make(map[string][]int)

	for {
		block := iter.Next()

		for _, tx := range block.Transactions {
			txID := hex.EncodeToString(tx.ID)

		Outputs:
			for outIdx, out := range tx.Vout {
				if spentTXOs[txID] != nil {
					for _, spentOut := range spentTXOs[txID] {
						if spentOut == outIdx {
							continue Outputs
						}
					}
				}

				outs := utxo[txID]
				outs.Outputs = append(outs.Outputs, out)
				utxo[txID] = outs
			}

			if IsCoinbaseTX(tx) == false {
				for _, in := range tx.Vin {
					inTxID := hex.EncodeToString(in.TxID)
					spentTXOs[inTxID] = append(spentTXOs[inTxID], in.Vout)
				}
			}
		}

		if len(block.PrevBlockHash) == 0 {
			break
		}
	}

	return utxo
}
