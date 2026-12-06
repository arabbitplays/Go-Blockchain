package blockchain

import (
	"encoding/hex"
	"fmt"

	"example.com/blockchainApp/util"
	"github.com/boltdb/bolt"
)

type UTXOSet struct {
	blockchain *Blockchain
}

const utxoBucket = "chainstate"

func NewUTXOSet(bc *Blockchain) *UTXOSet {
	return &UTXOSet{bc}
}

func (u UTXOSet) Reindex() error {
	db := u.blockchain.db
	bucketName := []byte(utxoBucket)

	err := db.Update(func(tx *bolt.Tx) error {
		tx.DeleteBucket(bucketName)
		_, err := tx.CreateBucket(bucketName)
		return err
	})
	if err != nil {
		return err
	}

	utxos := u.blockchain.FindUTXO()

	db.Update(func(tx *bolt.Tx) error {
		b := tx.Bucket(bucketName)
		if b == nil {
			return fmt.Errorf("Bucket %s does not exist", utxoBucket)
		}

		for _, utxo := range utxos {
			key := utxo.getKey()
			serializedOut, err := util.GobEncode(utxo.output)
			if err != nil {
				return err
			}
			if err = b.Put(key, serializedOut); err != nil {
				return err
			}
		}
		return nil
	})

	return nil
}

func (u UTXOSet) Update(block *Block) error {
	db := u.blockchain.db

	err := db.Update(func(dbTX *bolt.Tx) error {
		b := dbTX.Bucket([]byte(utxoBucket))
		if b == nil {
			return fmt.Errorf("Bucket %s does not exist", utxoBucket)
		}

		for _, tx := range block.Transactions {
			if IsCoinbaseTX(tx) == false {
				for _, in := range tx.Vin {
					key := encodeUTXOKey(in.TxID, in.Vout)
					if err := b.Delete(key); err != nil {
						return err
					}
				}
			}

			for outIdx, out := range tx.Vout {
				key := encodeUTXOKey(tx.ID, outIdx)
				outBytes, err := util.GobEncode(out)
				if err != nil {
					return err
				}

				if err = b.Put(key, outBytes); err != nil {
					return err
				}
			}
		}

		return nil
	})
	return err
}

func (u UTXOSet) FindSpendableOutputs(publicKeyHash []byte, amount int) (int, map[string][]int, error) {
	unspentOutputs := make(map[string][]int)
	accumulatedValue := 0

	db := u.blockchain.db

	err := db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(utxoBucket))
		if b == nil {
			return fmt.Errorf("Bucket %s does not exist", utxoBucket)
		}
		c := b.Cursor()

		for k, v := c.First(); k != nil; k, v = c.Next() {
			txID, outIdx := decodeUTXOKey(k)
			encodedTXID := hex.EncodeToString(txID)
			out, err := util.GobDecode[TXOutput](v)
			if err != nil {
				return fmt.Errorf("Corrupted data in utxo: %v", err)
			}

			if out.IsLockedWithKey(publicKeyHash) && accumulatedValue < amount {
				accumulatedValue += out.Value
				unspentOutputs[encodedTXID] = append(unspentOutputs[encodedTXID], outIdx)
			}
		}

		return nil
	})

	return accumulatedValue, unspentOutputs, err
}

func (u UTXOSet) FindUnspentOutputs(publicKeyHash []byte) ([]TXOutput, error) {
	var unspentOutputs []TXOutput

	db := u.blockchain.db

	err := db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(utxoBucket))
		if b == nil {
			return fmt.Errorf("Bucket %s does not exist", utxoBucket)
		}
		c := b.Cursor()

		for k, v := c.First(); k != nil; k, v = c.Next() {
			out, err := util.GobDecode[TXOutput](v)
			if err != nil {
				return fmt.Errorf("Corrupted data in utxo: %v", err)
			}

			if out.IsLockedWithKey(publicKeyHash) {
				unspentOutputs = append(unspentOutputs, *out)
			}
		}

		return nil
	})

	return unspentOutputs, err
}

func (u UTXOSet) Contains(txID []byte, outIdx int) bool {
	db := u.blockchain.db
	var found bool

	err := db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(utxoBucket))
		if b == nil {
			return fmt.Errorf("Bucket %s does not exist", utxoBucket)
		}

		key := encodeUTXOKey(txID, outIdx)
		found = b.Get(key) != nil
		return nil
	})
	if err != nil {
		return false
	}

	return found
}
