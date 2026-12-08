package blockchain

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"encoding/hex"
	"math/big"
)

func (bc *Blockchain) VerifyTransaction(tx *Transaction) bool {
	referencedTransactions := bc.findReferencedTransactions(tx)
	if tx.verify(referencedTransactions) == false {
		return false
	}

	if IsCoinbaseTX(tx) {
		return true
	}

	utxoSet := newUTXOSet(bc)
	return verifyTransactionInputsAreUTXO(tx, utxoSet)
}

func (tx *Transaction) verify(prevTXs map[string]Transaction) bool {
	recomputedHash := tx.hash()
	if bytes.Equal(tx.ID, recomputedHash) == false {
		return false
	}

	if IsCoinbaseTX(tx) {
		return true
	}

	return tx.verifyValueConservation(prevTXs) && tx.verifySignature(prevTXs)
}

func (tx *Transaction) verifyValueConservation(prevTXs map[string]Transaction) bool {
	var inputValue, outputValue int
	for _, in := range tx.Inputs {
		prevTX, ok := prevTXs[hex.EncodeToString(in.TxID)]
		if !ok || in.Vout < 0 || in.Vout >= len(prevTX.Outputs) {
			return false
		}

		inputValue += prevTX.Outputs[in.Vout].Value
	}

	for _, out := range tx.Outputs {
		if out.Value < 0 {
			return false
		}
		outputValue += out.Value
	}

	return inputValue >= outputValue
}

func (tx *Transaction) verifySignature(prevTXs map[string]Transaction) bool {
	txCopy := tx.trimmedCopy()
	curve := elliptic.P256()

	for inIdx, in := range tx.Inputs {
		prevTX, ok := prevTXs[hex.EncodeToString(in.TxID)]
		if !ok || in.Vout < 0 || in.Vout >= len(prevTX.Outputs) {
			return false
		}
		if len(in.Signature) != 2*coordinateSize || len(in.PubKey) != 2*coordinateSize {
			return false
		}

		prevOutput := prevTX.Outputs[in.Vout]
		if !in.UsesKey(prevOutput.PubKeyHash) { // check, that the input has the right public key to spend the output
			return false
		}
		txCopy.Inputs[inIdx].PubKey = prevOutput.PubKeyHash
		txCopy.ID = txCopy.hash()
		txCopy.Inputs[inIdx].PubKey = nil

		r := big.Int{}
		s := big.Int{}
		r.SetBytes(in.Signature[:coordinateSize])
		s.SetBytes(in.Signature[coordinateSize:])

		x := big.Int{}
		y := big.Int{}
		x.SetBytes(in.PubKey[:coordinateSize])
		y.SetBytes(in.PubKey[coordinateSize:])

		rawPubKey := ecdsa.PublicKey{Curve: curve, X: &x, Y: &y}

		if ecdsa.Verify(&rawPubKey, txCopy.ID, &r, &s) == false {
			return false
		}
	}

	return true
}

// checks, that all the inputs of a tx are in the utxo set
func verifyTransactionInputsAreUTXO(tx *Transaction, utxoSet *utxoSet) bool {
	for _, in := range tx.Inputs {
		if utxoSet.contains(in.TxID, in.Vout) == false {
			return false
		}
	}

	return true
}
