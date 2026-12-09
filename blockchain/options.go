package blockchain

import (
	"fmt"

	"example.com/blockchainApp/util"
	"github.com/boltdb/bolt"
)

type Options struct {
	GenesisAddress          BlockchainAddress
	POWDifficulty           int
	BlockSubsidy            int
	MinTransactionsPerBlock int
}

const optionsBucket = "options"
const blockchainOptionsKey = "bc"

func NewDefaultOptions() Options {
	options := Options{
		GenesisAddress:          BlockchainAddress("154DM8ef4YhkRndvSkZkhQP3MuWTodpv95"),
		POWDifficulty:           20,
		BlockSubsidy:            10,
		MinTransactionsPerBlock: 1,
	}
	return options
}

func (opt Options) store(db *bolt.DB) error {
	return db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(optionsBucket))
		var err error
		if b == nil {
			b, err = tx.CreateBucket([]byte(optionsBucket))
			if err != nil {
				return err
			}
		}

		optionsBytes, err := util.GobEncode(opt)
		if err != nil {
			return err
		}
		return b.Put([]byte(blockchainOptionsKey), optionsBytes)
	})
}

func loadOptions(db *bolt.DB) (Options, error) {
	var opt Options

	err := db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(optionsBucket))
		if b == nil {
			return fmt.Errorf("%s: %w", optionsBucket, ErrBucketNotFound)
		}

		bytes := b.Get([]byte(blockchainOptionsKey))
		if len(bytes) == 0 {
			return fmt.Errorf("options not found")
		}
		optionsPtr, err := util.GobDecode[Options](bytes)
		if err != nil {
			return err
		}

		opt = *optionsPtr
		return nil
	})
	if err != nil {
		return Options{}, err
	}

	return opt, nil
}
