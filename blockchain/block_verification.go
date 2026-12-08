package blockchain

import (
	"bytes"
	"encoding/hex"
)

func (bc *Blockchain) VerifyNextBlock(block *Block) bool {
	return bc.verifyNextBlock(block)
}

func (bc *Blockchain) verifyNextBlock(block *Block) bool {
	prevBlock, err := bc.GetBlock(block.PrevBlockHash)
	if err != nil || prevBlock.Height+1 != block.Height {
		return false
	}

	// TODO remove this once proper sidechain checking is implemented
	// validation of transactions uses UTXO and prevTX that are found starting from the current tip
	tipHash, _ := bc.Tip()
	if bytes.Equal(tipHash, prevBlock.Hash) == false {
		return false
	}

	return bc.VerifyProofOfWork(block) && bc.VerifyTransactionsForBlock(block.Transactions)
}

func (bc *Blockchain) VerifyProofOfWork(block *Block) bool {
	pow := NewProofOfWork(block, bc.options.POWDifficulty)
	return pow.Validate()
}

// checks that
//   - at max one cointbase tx exists with at max subsidy value
//   - no input is used twice by all of the transactions
//   - only utxo are used as input
//   - value is perserved
//   - the signatures are valid
func (bc *Blockchain) VerifyTransactionsForBlock(transactions []*Transaction) bool {
	for _, tx := range transactions {
		if bc.VerifyTransaction(tx) == false {
			return false
		}
	}

	return verifyTransactionsDontDoubleCount(transactions) && bc.verifyCoinbaseTransaction(transactions)
}

func verifyTransactionsDontDoubleCount(transactions []*Transaction) bool {
	spentOutputs := make(map[string]struct{})

	for _, tx := range transactions {
		if IsCoinbaseTX(tx) {
			continue
		}

		for _, in := range tx.Inputs {
			key, err := encodeUTXOKey(in.TxID, in.Vout)
			if err != nil {
				return false
			}
			encodedKey := hex.EncodeToString(key)

			if _, seen := spentOutputs[encodedKey]; seen {
				return false
			}

			spentOutputs[encodedKey] = struct{}{}
		}
	}

	return true
}

func (bc *Blockchain) verifyCoinbaseTransaction(transactions []*Transaction) bool {
	foundCoinbase := false

	for _, tx := range transactions {
		if IsCoinbaseTX(tx) {
			if foundCoinbase {
				// only one coinbase tx per block
				return false
			}
			if len(tx.Outputs) != 1 || tx.Outputs[0].Value > bc.options.BlockSubsidy {
				return false
			}
			foundCoinbase = true
			continue
		}
	}

	return foundCoinbase
}
