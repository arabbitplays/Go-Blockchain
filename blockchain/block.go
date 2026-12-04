package blockchain

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"time"
)

type Block struct {
	Timestamp     int64
	Transactions  []*Transaction
	PrevBlockHash []byte
	Hash          []byte
	Nonce         int
	Height        int
}

const genesisCoinbaseData = "Didicado mi cariña, mi esperanza y mi estrella"

func newBlock(transactions []*Transaction, prevBlockHash []byte, height int) *Block {
	block := &Block{time.Now().Unix(), transactions, prevBlockHash, []byte{}, 0, height}

	pow := NewProofOfWork(block)
	nonce, hash := pow.Run()

	block.Hash = hash[:]
	block.Nonce = nonce
	return block
}

func newGenesisBlock(address string) *Block {
	coinbase := NewCoinbaseTX(address, genesisCoinbaseData)
	return newBlock([]*Transaction{coinbase}, []byte{}, 0)
}

func (block *Block) hashTransactions() []byte {
	var transactions [][]byte
	for _, tx := range block.Transactions {
		transactions = append(transactions, tx.hashableData())
	}

	merkleTree := newMerkleTree(transactions)

	return merkleTree.root.data
}

func (block *Block) Serialize() ([]byte, error) {
	var result bytes.Buffer
	encoder := gob.NewEncoder(&result)

	err := encoder.Encode(block)
	if err != nil {
		return nil, fmt.Errorf("encoding block failed: %v", err)
	}

	return result.Bytes(), err
}

func DeserializeBlock(d []byte) (*Block, error) {
	var block Block

	decoder := gob.NewDecoder(bytes.NewReader(d))
	err := decoder.Decode(&block)
	if err != nil {
		return nil, fmt.Errorf("decoding block failed: %v", err)
	}

	return &block, err
}
