package blockchain

import (
	"fmt"
	"log"

	"example.com/blockchainApp/util"
	"github.com/boltdb/bolt"
)

type Options struct {
	GenesisAddress          string
	POWDifficulty           int
	BlockSubsidy            int
	MinTransactionsPerBlock int
}

const optionsBucket = "options"
const blockchainOptionsKey = "bc"

func NewOptions() Options {
	options := Options{
		GenesisAddress:          "154DM8ef4YhkRndvSkZkhQP3MuWTodpv95",
		POWDifficulty:           20,
		BlockSubsidy:            10,
		MinTransactionsPerBlock: 1,
	}
	return options
}

func (opt Options) Store(db *bolt.DB) {
	err := db.Update(func(tx *bolt.Tx) error {
		bucketKey := []byte(optionsBucket)
		b := tx.Bucket(bucketKey)
		var err error

		if b == nil {
			b, err = tx.CreateBucket([]byte(optionsBucket))
			if err != nil {
				log.Panic(err)
			}
		}

		optionsBytes, _ := util.GobEncode(opt)
		err = b.Put([]byte(blockchainOptionsKey), optionsBytes)
		if err != nil {
			log.Panic(err)
		}

		return nil
	})
	if err != nil {
		log.Panic(err)
	}
}

func LoadOptions(db *bolt.DB) Options {
	var opt Options

	err := db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(optionsBucket))
		if b == nil {
			return fmt.Errorf("Bucket %s does not exist", optionsBucket)
		}

		bytes := b.Get([]byte(blockchainOptionsKey))
		optionsPtr, err := util.GobDecode[Options](bytes)
		if err != nil {
			return fmt.Errorf("Malformed options stored in db")
		}

		opt = *optionsPtr

		return nil
	})
	if err != nil {
		log.Panic(err)
	}

	return opt
}
