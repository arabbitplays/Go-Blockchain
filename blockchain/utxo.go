package blockchain

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"log"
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

func (utxo utxo) getKey() []byte {
	return encodeUTXOKey(utxo.txID, utxo.outputIdx)
}

func encodeUTXOKey(txID []byte, outIdx int) []byte {
	if len(txID) != txIDLength {
		// TODO return this error
		log.Panic("Invalid transaction id length")
	}

	key := make([]byte, utxoKeyLength)
	copy(key[:txIDLength], txID)
	binary.BigEndian.PutUint32(key[txIDLength:], uint32(outIdx))

	return key
}

func decodeUTXOKey(key []byte) (txID []byte, outIdx int) {
	if len(key) != utxoKeyLength {
		log.Panic(fmt.Errorf("invalid UTXO key length: got %d, want %d", len(key), utxoKeyLength))
	}

	txID = make([]byte, txIDLength)
	copy(txID, key[:txIDLength])
	outIdx = int(binary.BigEndian.Uint32(key[txIDLength:]))

	return txID, outIdx
}
