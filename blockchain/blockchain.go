package blockchain

import (
	"bytes"
	"crypto/ecdsa"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/boltdb/bolt"
)

type Blockchain struct {
	tip       []byte
	tipHeight int
	db        *bolt.DB
}

const GenesisDBFile = "genesis.db"
const DBFile = "blockchain_%s.db"
const blocksBucket = "blocks"

// dataDir is the directory where blockchain and wallet files are stored.
// Tests override it so they do not write into the package directory.
var dataDir = "."

// TODO replace this by blockchain options
// SetDataDir changes the directory used for blockchain and wallet files.
func SetDataDir(dir string) {
	dataDir = dir
}

// DataDir returns the directory used for blockchain and wallet files.
func DataDir() string {
	return dataDir
}

func dataFilePath(name string) string {
	return filepath.Join(dataDir, name)
}

func (bc *Blockchain) MineBlock(transactions []*Transaction) (*Block, error) {
	for _, tx := range transactions {
		if bc.VerifyTransaction(tx) == false {
			log.Panic("Transaction has invalid signature")
		}
	}

	lastBlock, err := bc.GetLastBlock()
	if err != nil {
		return nil, err
	}

	newBlock := newBlock(transactions, lastBlock.Hash, lastBlock.Height+1)
	return newBlock, nil
}

// Adds a block to the blockchain database and updates the tip if the block is the tip of the longest subchain
// Does not validate, it assumes, that the block has a predecessor in the database and a valid proof of work
func (bc *Blockchain) AddBlock(newBlock *Block) error {
	err := bc.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		encodedBlock, _ := newBlock.Serialize()
		err := b.Put(newBlock.Hash, encodedBlock)
		if err != nil {
			return err
		}

		if newBlock.Height > bc.tipHeight {
			err = b.Put([]byte("l"), newBlock.Hash)
			if err != nil {
				return err
			}

			bc.tip = newBlock.Hash
			bc.tipHeight = newBlock.Height
		}

		return nil
	})
	return err
}

func CreateFromGenesis(nodeID string) (*Blockchain, error) {
	if dbExists(GenesisDBFile) == false {
		return nil, fmt.Errorf("No genesis DB exists!")
	}

	dbFile := dataFilePath(fmt.Sprintf(DBFile, nodeID))
	if dbExists(dbFile) {
		return nil, fmt.Errorf("Blockchain %s already exists!", dbFile)
	}

	_, err := CopyFile(GenesisDBFile, dbFile)
	if err != nil {
		return nil, err
	}
	return Open(nodeID)
}

func Create(nodeID string, address string) (*Blockchain, error) {
	dbFile := dataFilePath(fmt.Sprintf(DBFile, nodeID))
	if dbExists(dbFile) {
		return nil, fmt.Errorf("Blockchain %s already exists!", dbFile)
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

	bc := Blockchain{tip: tip, tipHeight: genesis.Height, db: db}

	utxoSet := NewUTXOSet(&bc)
	utxoSet.Reindex()

	return &bc, nil
}

func Open(nodeID string) (*Blockchain, error) {
	dbFile := dataFilePath(fmt.Sprintf(DBFile, nodeID))
	if dbExists(dbFile) == false {
		return nil, fmt.Errorf("Blockchain %s does not exist, create one first!", dbFile)
	}

	db, err := bolt.Open(dbFile, 0600, nil)
	if err != nil {
		log.Panic(err)
	}

	var tip []byte
	var tipHeight int

	err = db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		if b == nil {
			return fmt.Errorf("bucket %q not found", blocksBucket)
		}

		lastHash := b.Get([]byte("l"))
		if len(lastHash) == 0 {
			return errors.New("last block hash not found")
		}
		// b.Get returns memory owned by the transaction, so copy it before
		// the transaction ends.
		tip = append([]byte(nil), lastHash...)

		blockData := b.Get(tip)
		if len(blockData) == 0 {
			return fmt.Errorf("block %x not found", tip)
		}

		lastBlock, err := DeserializeBlock(blockData)
		if err != nil {
			return err
		}
		tipHeight = lastBlock.Height

		return nil
	})
	if err != nil {
		log.Panic(err)
	}

	bc := Blockchain{tip: tip, tipHeight: tipHeight, db: db}

	return &bc, nil
}

func (bc *Blockchain) Close() {
	bc.db.Close()
}

func Destroy(nodeID string) {
	filename := dataFilePath(fmt.Sprintf(DBFile, nodeID))
	os.Remove(filename)
}

func dbExists(dbFile string) bool {
	if _, err := os.Stat(dbFile); os.IsNotExist(err) {
		return false
	}
	return true
}

func (bc *Blockchain) VerifyTransaction(tx *Transaction) bool {
	referencedTransactions := bc.findReferencedTransactions(tx)
	return tx.verify(referencedTransactions)
}

func (bc *Blockchain) SignTransaction(privateKey ecdsa.PrivateKey, tx *Transaction) {
	referencedTransactions := bc.findReferencedTransactions(tx)
	tx.sign(privateKey, referencedTransactions)
}

func (bc *Blockchain) findReferencedTransactions(tx *Transaction) map[string]Transaction {
	prevTXs := make(map[string]Transaction)

	for _, in := range tx.Vin {
		refTX, err := bc.findTransaction(in.TxID)
		if err != nil {
			// Leave the reference out; verify() treats a missing prev tx as
			// invalid instead of panicking on a zero-value transaction.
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
