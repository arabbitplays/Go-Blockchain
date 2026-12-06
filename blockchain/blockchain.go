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

	"example.com/blockchainApp/util"
	"github.com/boltdb/bolt"
)

type Blockchain struct {
	tip       []byte
	tipHeight int
	db        *bolt.DB
	options   Options
}

const GenesisDBFile = "genesis.db"
const DBFile = "blockchain_%s.db"
const blocksBucket = "blocks"

func DBFilePath(dataDir string, nodeID string) string {
	fileName := fmt.Sprintf(DBFile, nodeID)
	return filepath.Join(dataDir, fileName)
}

func GenesisDBFilePath(dataDir string) string {
	return filepath.Join(dataDir, GenesisDBFile)
}

func (bc *Blockchain) MineBlock(transactions []*Transaction) (*Block, error) {
	if bc.VerifyTransactionsForBlock(transactions) == false {
		return nil, fmt.Errorf("Invalid transactions for mining a block")
	}

	lastBlock, err := bc.GetLastBlock()
	if err != nil {
		return nil, err
	}

	newBlock := newBlock(transactions, lastBlock.Hash, lastBlock.Height+1, bc.options.POWDifficulty)
	return newBlock, nil
}

// Adds a block to the blockchain database and updates the tip if the block is the tip of the longest subchain
// Does not validate, it assumes, that the block has a predecessor in the database and a valid proof of work
func (bc *Blockchain) AddBlock(newBlock *Block) error {
	err := bc.db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		encodedBlock, _ := util.GobEncode(newBlock)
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

func CreateFromGenesis(dataDir string, nodeID string) (*Blockchain, error) {
	genesisDBFilePath := GenesisDBFilePath(dataDir)
	if dbExists(genesisDBFilePath) == false {
		return nil, fmt.Errorf("No genesis DB exists!")
	}

	dbFile := DBFilePath(dataDir, nodeID)
	if dbExists(dbFile) {
		return nil, fmt.Errorf("Blockchain %s already exists!", dbFile)
	}

	_, err := util.CopyFile(genesisDBFilePath, dbFile)
	if err != nil {
		return nil, err
	}
	return Open(dataDir, nodeID)
}

func Create(dataDir string, nodeID string, options Options) (*Blockchain, error) {
	dbFile := DBFilePath(dataDir, nodeID)
	if dbExists(dbFile) {
		return nil, fmt.Errorf("Blockchain %s already exists!", dbFile)
	}

	db, err := bolt.Open(dbFile, 0600, nil)
	if err != nil {
		log.Panic(err)
	}

	var tip []byte

	bc := Blockchain{db: db, options: options}
	genesis := bc.newGenesisBlock(options.GenesisAddress)

	err = db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucket([]byte(blocksBucket))
		if err != nil {
			log.Panic(err)
		}

		encodedBlock, _ := util.GobEncode(genesis)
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

	options.Store(db)

	bc.tip = tip
	bc.tipHeight = genesis.Height

	utxoSet := NewUTXOSet(&bc)
	utxoSet.Reindex()

	return &bc, nil
}

func Open(dataDir string, nodeID string) (*Blockchain, error) {
	dbFile := DBFilePath(dataDir, nodeID)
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

		lastBlock, err := util.GobDecode[Block](blockData)
		if err != nil {
			return err
		}
		tipHeight = lastBlock.Height

		return nil
	})
	if err != nil {
		log.Panic(err)
	}

	opt := LoadOptions(db)

	bc := Blockchain{tip: tip, tipHeight: tipHeight, db: db, options: opt}

	return &bc, nil
}

func (bc *Blockchain) Close() {
	bc.db.Close()
}

func Destroy(dataDir string, nodeID string) {
	filename := DBFilePath(dataDir, nodeID)
	os.Remove(filename)
}

func dbExists(dbFile string) bool {
	if _, err := os.Stat(dbFile); os.IsNotExist(err) {
		return false
	}
	return true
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
