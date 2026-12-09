package blockchain

import (
	"bytes"
)

type TXOutput struct {
	Value      int
	PubKeyHash []byte
}

type TXOutputs struct {
	Outputs []TXOutput
}

func NewTXOutput(value int, address BlockchainAddress) *TXOutput {
	out := TXOutput{value, nil}
	out.Lock(address)

	return &out
}

func (out *TXOutput) Lock(address BlockchainAddress) {
	pubKeyHash := address.GetPublicKeyHash()
	out.PubKeyHash = pubKeyHash
}

func (out *TXOutput) IsLockedWithKey(pubKeyHash []byte) bool {
	return bytes.Equal(out.PubKeyHash, pubKeyHash)
}
