package blockchain

import (
	"encoding/hex"
	"fmt"

	"example.com/blockchainApp/util"
	"github.com/boltdb/bolt"
)

type utxoSet struct {
	blockchain *Blockchain
}

const utxoBucket = "chainstate"

func newUTXOSet(bc *Blockchain) *utxoSet {
	return &utxoSet{bc}
}

func (u *utxoSet) reindex() error {
	// Rebuild the chainstate from a consistent tip and do not let block
	// acceptance change the chain while it runs.
	u.blockchain.acceptLock.Lock()
	defer u.blockchain.acceptLock.Unlock()

	db := u.blockchain.db
	bucketName := []byte(utxoBucket)

	utxos, err := u.blockchain.findUTXO()
	if err != nil {
		return err
	}

	err = db.Update(func(tx *bolt.Tx) error {
		if err := tx.DeleteBucket(bucketName); err != nil && err != bolt.ErrBucketNotFound {
			return err
		}
		b, err := tx.CreateBucket(bucketName)
		if err != nil {
			return err
		}

		for _, utxo := range utxos {
			key, err := utxo.getKey()
			if err != nil {
				return err
			}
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

	return err
}

func (u *utxoSet) update(dbTX *bolt.Tx, block *Block) error {
	b := dbTX.Bucket([]byte(utxoBucket))
	if b == nil {
		return fmt.Errorf("%s: %w", utxoBucket, ErrBucketNotFound)
	}

	for _, tx := range block.Transactions {
		if !IsCoinbaseTX(tx) {
			for _, in := range tx.Inputs {
				key, err := encodeUTXOKey(in.TxID, in.Vout)
				if err != nil {
					return err
				}
				if err := b.Delete(key); err != nil {
					return err
				}
			}
		}

		for outIdx, out := range tx.Outputs {
			key, err := encodeUTXOKey(tx.ID, outIdx)
			if err != nil {
				return err
			}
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
}

func (u *utxoSet) findSpendableOutputs(publicKeyHash []byte, amount int) (int, map[string][]int, error) {
	unspentOutputs := make(map[string][]int)
	accumulatedValue := 0

	db := u.blockchain.db

	err := db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(utxoBucket))
		if b == nil {
			return fmt.Errorf("%s: %w", utxoBucket, ErrBucketNotFound)
		}
		c := b.Cursor()

		for k, v := c.First(); k != nil; k, v = c.Next() {
			txID, outIdx, err := decodeUTXOKey(k)
			if err != nil {
				return err
			}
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

func (u *utxoSet) findUnspentOutputs(publicKeyHash []byte) ([]TXOutput, error) {
	var unspentOutputs []TXOutput

	db := u.blockchain.db

	err := db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(utxoBucket))
		if b == nil {
			return fmt.Errorf("%s: %w", utxoBucket, ErrBucketNotFound)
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

func (u *utxoSet) contains(txID []byte, outIdx int) bool {
	db := u.blockchain.db
	var found bool

	err := db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte(utxoBucket))
		if b == nil {
			return fmt.Errorf("%s: %w", utxoBucket, ErrBucketNotFound)
		}

		key, err := encodeUTXOKey(txID, outIdx)
		if err != nil {
			return err
		}
		found = b.Get(key) != nil
		return nil
	})
	if err != nil {
		return false
	}

	return found
}
