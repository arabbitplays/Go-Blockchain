package blockchain

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"example.com/blockchainApp/util"
	"github.com/boltdb/bolt"
)

const (
	GenesisDBFile = "genesis.db"
	DBFile        = "blockchain_%s.db"
)

func CreateFromGenesis(dataDir string, nodeID string) (*Blockchain, error) {
	genesisDBFilePath := genesisDBFilePath(dataDir)
	exists, err := dbExists(genesisDBFilePath)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, fmt.Errorf("%s: %w", genesisDBFilePath, ErrGenesisNotFound)
	}

	dbFile := dbFilePath(dataDir, nodeID)
	exists, err = dbExists(dbFile)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("%s: %w", dbFile, ErrBlockchainExists)
	}

	if _, err := util.CopyFile(genesisDBFilePath, dbFile); err != nil {
		return nil, err
	}
	return Open(dataDir, nodeID)
}

func Create(dataDir string, nodeID string, options Options) (*Blockchain, error) {
	dbFile := dbFilePath(dataDir, nodeID)
	exists, err := dbExists(dbFile)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, fmt.Errorf("%s: %w", dbFile, ErrBlockchainExists)
	}

	db, err := bolt.Open(dbFile, 0600, nil)
	if err != nil {
		return nil, err
	}

	var tip []byte

	bc := Blockchain{db: db, options: options}
	genesis, err := bc.newGenesisBlock(options.GenesisAddress)
	if err != nil {
		db.Close()
		return nil, err
	}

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

	if err = options.store(db); err != nil {
		db.Close()
		return nil, err
	}

	bc.storeTip(tip, genesis.Height)

	utxoSet := newUTXOSet(&bc)
	if err = utxoSet.reindex(); err != nil {
		db.Close()
		return nil, err
	}

	return &bc, nil
}

func (bc *Blockchain) StoreAsGenesisDB(dataDir string, nodeID string) error {
	if _, err := util.CopyFile(dbFilePath(dataDir, nodeID), genesisDBFilePath(dataDir)); err != nil {
		return fmt.Errorf("create genesis DB: %w", err)
	}
	return nil
}

func Quarantine(dataDir string, nodeID string) error {
	dbFile := dbFilePath(dataDir, nodeID)
	exists, err := dbExists(dbFile)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	backup := dbFile + ".corrupt-" + time.Now().Format("20060102T150405")
	if err := os.Rename(dbFile, backup); err != nil {
		return fmt.Errorf("quarantine corrupted blockchain db %s: %w", dbFile, err)
	}
	return nil
}

func Destroy(dataDir string, nodeID string) error {
	filename := dbFilePath(dataDir, nodeID)
	if err := os.Remove(filename); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func dbFilePath(dataDir string, nodeID string) string {
	fileName := fmt.Sprintf(DBFile, nodeID)
	return filepath.Join(dataDir, fileName)
}

func genesisDBFilePath(dataDir string) string {
	return filepath.Join(dataDir, GenesisDBFile)
}

func dbExists(dbFile string) (bool, error) {
	_, err := os.Stat(dbFile)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}
