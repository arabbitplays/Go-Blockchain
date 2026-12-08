package blockchain

import (
	"fmt"
	"log"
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
	if dbExists(genesisDBFilePath) == false {
		return nil, fmt.Errorf("%s: %w", genesisDBFilePath, ErrGenesisNotFound)
	}

	dbFile := dbFilePath(dataDir, nodeID)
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
	dbFile := dbFilePath(dataDir, nodeID)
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

func (bc *Blockchain) StoreAsGenesisDB(dataDir string, nodeID string) {
	if _, copyErr := util.CopyFile(dbFilePath(dataDir, nodeID), genesisDBFilePath(dataDir)); copyErr != nil {
		log.Printf("Failed to create genesis DB: %v", copyErr)
	} else {
		log.Println("Created a genesis DB")
	}
}

func Quarantine(dataDir string, nodeID string) {
	dbFile := dbFilePath(dataDir, nodeID)
	if dbExists(dbFile) {
		backup := dbFile + ".corrupt-" + time.Now().Format("20060102T150405")
		if renameErr := os.Rename(dbFile, backup); renameErr != nil {
			log.Panicf("failed to quarantine corrupted blockchain db %s: %v", dbFile, renameErr)
		}
		log.Printf("Quarantined corrupted blockchain db to %s", backup)
	}
}

func Destroy(dataDir string, nodeID string) {
	filename := dbFilePath(dataDir, nodeID)
	os.Remove(filename)
}

func dbFilePath(dataDir string, nodeID string) string {
	fileName := fmt.Sprintf(DBFile, nodeID)
	return filepath.Join(dataDir, fileName)
}

func genesisDBFilePath(dataDir string) string {
	return filepath.Join(dataDir, GenesisDBFile)
}

func dbExists(dbFile string) bool {
	if _, err := os.Stat(dbFile); os.IsNotExist(err) {
		return false
	}
	return true
}
