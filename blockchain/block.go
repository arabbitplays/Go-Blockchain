package blockchain

import (
	"crypto/sha256"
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

func (bc *Blockchain) newGenesisBlock(address BlockchainAddress) (*Block, error) {
	coinbase, err := bc.NewCoinbaseTX(address, genesisCoinbaseData)
	if err != nil {
		return nil, err
	}
	return newBlock([]*Transaction{coinbase}, []byte{}, 0, bc.options.POWDifficulty), nil
}

func (block *Block) hashTransactions() []byte {
	var transactions [][]byte
	for _, tx := range block.Transactions {
		transactions = append(transactions, tx.hashableData())
	}

	merkleTree, err := newMerkleTree(transactions)
	if err != nil {
		// An empty block should not exist, but keep hashing deterministic.
		empty := sha256.Sum256(nil)
		return empty[:]
	}

	return merkleTree.root.data
}
