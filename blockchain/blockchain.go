package blockchain

import (
	"crypto/ecdsa"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"example.com/blockchainApp/util"
	"github.com/boltdb/bolt"
)

type tipState struct {
	hash   []byte
	height int
}

type Blockchain struct {
	tipState   atomic.Pointer[tipState]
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

const blocksBucket = "blocks"

func Open(dataDir string, nodeID string) (*Blockchain, error) {
	dbFile := dbFilePath(dataDir, nodeID)
	exists, err := dbExists(dbFile)
	if err != nil {
		return nil, err
	}
	if !exists {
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

	opt, err := loadOptions(db)
	if err != nil {
		db.Close()
		return nil, err
	}

	bc := Blockchain{db: db, options: opt}
	bc.storeTip(tip, tipHeight)

	return &bc, nil
}

func (bc *Blockchain) MineBlock(transactions []*Transaction) (*Block, error) {
	if !bc.VerifyTransactionsForBlock(transactions) {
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

	if tip := bc.tipState.Load(); tip == nil || newBlock.Height > tip.height {
		err = b.Put([]byte("l"), newBlock.Hash)
		if err != nil {
			return false, err
		}

		return true, nil
	}

	return false, nil
}

func (bc *Blockchain) Close() error {
	return bc.db.Close()
}

func (bc *Blockchain) signTransaction(privateKey ecdsa.PrivateKey, tx *Transaction) error {
	referencedTransactions := bc.findReferencedTransactions(tx)
	return tx.sign(privateKey, referencedTransactions)
}

// tip returns a consistent snapshot of the current chain tip. The returned
// hash is a copy and may be modified by the caller.
func (bc *Blockchain) tip() (hash []byte, height int) {
	tip := bc.tipState.Load()
	if tip == nil {
		return nil, 0
	}
	return append([]byte(nil), tip.hash...), tip.height
}

// storeTip publishes a new tip. The hash is copied so the snapshot is
// immutable once visible to readers.
func (bc *Blockchain) storeTip(hash []byte, height int) {
	bc.tipState.Store(&tipState{
		hash:   append([]byte(nil), hash...),
		height: height,
	})
}
