package blockchain

import "encoding/hex"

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

	return verifyTransactionsDontDoubleCount(transactions) && verifyCoinbaseTransaction(transactions)
}

func verifyTransactionsDontDoubleCount(transactions []*Transaction) bool {
	spentOutputs := make(map[string]struct{})

	for _, tx := range transactions {
		if IsCoinbaseTX(tx) {
			continue
		}

		for _, in := range tx.Vin {
			key := encodeUTXOKey(in.TxID, in.Vout)
			encodedKey := hex.EncodeToString(key)

			if _, seen := spentOutputs[encodedKey]; seen {
				return false
			}

			spentOutputs[encodedKey] = struct{}{}
		}
	}

	return true
}

func verifyCoinbaseTransaction(transactions []*Transaction) bool {
	foundCoinbase := false

	for _, tx := range transactions {
		if IsCoinbaseTX(tx) {
			if foundCoinbase {
				// only one coinbase tx per block
				return false
			}
			if len(tx.Vout) != 1 || tx.Vout[0].Value > subsidy {
				return false
			}
			foundCoinbase = true
			continue
		}
	}

	return foundCoinbase
}
