package blockchain

import (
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

func newBlock(transactions []*Transaction, prevBlockHash []byte, height int, powDifficulty int) *Block {
	block := &Block{time.Now().Unix(), transactions, prevBlockHash, []byte{}, 0, height}

	pow := NewProofOfWork(block, powDifficulty)
	nonce, hash := pow.Run()

	block.Hash = hash[:]
	block.Nonce = nonce
	return block
}

func (bc *Blockchain) newGenesisBlock(address BlockchainAddress) *Block {
	coinbase := bc.NewCoinbaseTX(address, genesisCoinbaseData)
	return newBlock([]*Transaction{coinbase}, []byte{}, 0, bc.options.POWDifficulty)
}

func (block *Block) hashTransactions() []byte {
	var transactions [][]byte
	for _, tx := range block.Transactions {
		transactions = append(transactions, tx.hashableData())
	}

	merkleTree := newMerkleTree(transactions)

	return merkleTree.root.data
}
