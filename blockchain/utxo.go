package blockchain

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

type utxo struct {
	txID      []byte
	outputIdx int
	output    TXOutput
}

const (
	txIDLength    = sha256.Size // 32
	outIdxLength  = 4
	utxoKeyLength = txIDLength + outIdxLength
)

func (utxo utxo) getKey() ([]byte, error) {
	return encodeUTXOKey(utxo.txID, utxo.outputIdx)
}

func encodeUTXOKey(txID []byte, outIdx int) ([]byte, error) {
	if len(txID) != txIDLength {
		return nil, fmt.Errorf("invalid transaction id length: expected %d, got %d", txIDLength, len(txID))
	}

	key := make([]byte, utxoKeyLength)
	copy(key[:txIDLength], txID)
	binary.BigEndian.PutUint32(key[txIDLength:], uint32(outIdx))

	return key, nil
}

func decodeUTXOKey(key []byte) ([]byte, int, error) {
	if len(key) != utxoKeyLength {
		return nil, -1, fmt.Errorf("invalid UTXO key length: expected %d, got %d", utxoKeyLength, len(key))
	}

	txID := make([]byte, txIDLength)
	copy(txID, key[:txIDLength])
	outIdx := int(binary.BigEndian.Uint32(key[txIDLength:]))

	return txID, outIdx, nil
}
