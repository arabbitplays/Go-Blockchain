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
	"sync"
	"sync/atomic"
	"time"

	"example.com/blockchainApp/util"
	"github.com/boltdb/bolt"
)

type tipState struct {
	hash   []byte
	height int
}

type Blockchain struct {
	tip        atomic.Pointer[tipState]
	acceptLock sync.Mutex
	db         *bolt.DB
	options    Options
}

var (
	ErrBucketNotFound     = errors.New("bucket not found")
	ErrTipNotFound        = errors.New("tip not found")
	ErrBlockNotFound      = errors.New("block not found")
	ErrBlockchainNotFound = errors.New("blockchain not found")
	ErrBlockchainExists   = errors.New("blockchain already exists")
	ErrGenesisNotFound    = errors.New("genesis db not found")
)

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

// Tip returns a consistent snapshot of the current chain tip. The returned
// hash is a copy and may be modified by the caller.
func (bc *Blockchain) Tip() (hash []byte, height int) {
	tip := bc.tip.Load()
	if tip == nil {
		return nil, 0
	}
	return append([]byte(nil), tip.hash...), tip.height
}

// storeTip publishes a new tip. The hash is copied so the snapshot is
// immutable once visible to readers.
func (bc *Blockchain) storeTip(hash []byte, height int) {
	bc.tip.Store(&tipState{
		hash:   append([]byte(nil), hash...),
		height: height,
	})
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

func (bc *Blockchain) putBlock(tx *bolt.Tx, newBlock *Block) (bool, error) {
	b := tx.Bucket([]byte(blocksBucket))
	encodedBlock, err := util.GobEncode(newBlock)
	if err != nil {
		return false, err
	}

	err = b.Put(newBlock.Hash, encodedBlock)
	if err != nil {
		return false, err
	}

	if tip := bc.tip.Load(); tip == nil || newBlock.Height > tip.height {
		err = b.Put([]byte("l"), newBlock.Hash)
		if err != nil {
			return false, err
		}

		return true, nil
	}

	return false, nil
}

func CreateFromGenesis(dataDir string, nodeID string) (*Blockchain, error) {
	genesisDBFilePath := GenesisDBFilePath(dataDir)
	if dbExists(genesisDBFilePath) == false {
		return nil, fmt.Errorf("%s: %w", genesisDBFilePath, ErrGenesisNotFound)
	}

	dbFile := DBFilePath(dataDir, nodeID)
	if dbExists(dbFile) {
		return nil, fmt.Errorf("%s: %w", dbFile, ErrBlockchainExists)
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
		return nil, fmt.Errorf("%s: %w", dbFile, ErrBlockchainExists)
	}

	db, err := bolt.Open(dbFile, 0600, nil)
	if err != nil {
		return nil, err
	}

	var tip []byte

	bc := Blockchain{db: db, options: options}
	genesis := bc.newGenesisBlock(options.GenesisAddress)

	err = db.Update(func(tx *bolt.Tx) error {
		b, err := tx.CreateBucket([]byte(blocksBucket))
		if err != nil {
			return err
		}

		encodedBlock, err := util.GobEncode(genesis)
		if err != nil {
			return err
		}
		if err = b.Put(genesis.Hash, encodedBlock); err != nil {
			return err
		}

		if err = b.Put([]byte("l"), genesis.Hash); err != nil {
			return err
		}

		tip = append([]byte(nil), genesis.Hash...)
		return nil
	})
	if err != nil {
		db.Close()
		return nil, err
	}

	if err = options.Store(db); err != nil {
		db.Close()
		return nil, err
	}

	bc.storeTip(tip, genesis.Height)

	utxoSet := NewUTXOSet(&bc)
	if err = utxoSet.Reindex(); err != nil {
		db.Close()
		return nil, err
	}

	return &bc, nil
}

func Open(dataDir string, nodeID string) (*Blockchain, error) {
	dbFile := DBFilePath(dataDir, nodeID)
	if dbExists(dbFile) == false {
		return nil, fmt.Errorf("%s: %w", dbFile, ErrBlockchainNotFound)
	}

	db, err := bolt.Open(dbFile, 0600, nil)
	if err != nil {
		return nil, err
	}

	var tip []byte
	var tipHeight int

	err = db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(blocksBucket))
		if b == nil {
			return fmt.Errorf("%s: %w", blocksBucket, ErrBucketNotFound)
		}

		lastHash := b.Get([]byte("l"))
		if len(lastHash) == 0 {
			return ErrTipNotFound
		}
		// b.Get returns memory owned by the transaction, so copy it before
		// the transaction ends.
		tip = append([]byte(nil), lastHash...)

		blockData := b.Get(tip)
		if len(blockData) == 0 {
			return fmt.Errorf("%x: %w", tip, ErrBlockNotFound)
		}

		lastBlock, err := util.GobDecode[Block](blockData)
		if err != nil {
			return err
		}
		tipHeight = lastBlock.Height

		return nil
	})
	if err != nil {
		db.Close()
		return nil, err
	}

	opt, err := LoadOptions(db)
	if err != nil {
		db.Close()
		return nil, err
	}

	bc := Blockchain{db: db, options: opt}
	bc.storeTip(tip, tipHeight)

	return &bc, nil
}

func (bc *Blockchain) Close() {
	bc.db.Close()
}

func Quarantine(dataDir string, nodeID string) {
	dbFile := DBFilePath(dataDir, nodeID)
	if dbExists(dbFile) {
		backup := dbFile + ".corrupt-" + time.Now().Format("20060102T150405")
		if renameErr := os.Rename(dbFile, backup); renameErr != nil {
			log.Panicf("failed to quarantine corrupted blockchain db %s: %v", dbFile, renameErr)
		}
		log.Printf("Quarantined corrupted blockchain db to %s", backup)
	}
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

	for _, in := range tx.Inputs {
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
