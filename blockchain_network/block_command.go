package blockchain_network

import (
	"bytes"
	"encoding/gob"
	"encoding/hex"
	"fmt"

	"example.com/blockchainApp/blockchain"
	"example.com/blockchainApp/network"
)

const blockCmd = "block"

type blockPayload struct {
	Block    []byte
	AddrFrom string
}

func (node *Node) SendBlockCommand(receiver string, block *blockchain.Block) {
	serializedBlock, err := block.Serialize()
	if err != nil {
		fmt.Printf("Failed to send block %s\n", hex.EncodeToString(block.Hash))
		return
	}

	payload := blockPayload{serializedBlock, node.server.Address}
	request := network.Request{Command: blockCmd, Data: payload}
	node.server.SendCommand(receiver, &request)
}

func (node *Node) HandleBlockCommand(data []byte) error {
	var buffer bytes.Buffer
	var payload blockPayload

	buffer.Write(data)
	dec := gob.NewDecoder(&buffer)
	err := dec.Decode(&payload)
	if err != nil {
		return err
	}

	block, err := blockchain.DeserializeBlock(payload.Block)
	if err != nil {
		return err
	}

	fmt.Printf("Received block %s\n", hex.EncodeToString(block.Hash))

	if validateNextBlock(node.blockchain, block) {
		node.blockchain.AddBlock(block)
	}

	if len(node.blocksInTransit) > 0 {
		node.RequestNextBlockInTransit(payload.AddrFrom)
	} else {
		utxo := blockchain.NewUTXOSet(node.blockchain)
		utxo.Reindex() // TODP use update here
	}

	return nil
}

func validateNextBlock(bc *blockchain.Blockchain, block *blockchain.Block) bool {
	lastBlock, err := bc.GetLastBlock()
	if err != nil {
		return false
	}

	if bytes.Equal(lastBlock.Hash, block.PrevBlockHash) == false || lastBlock.Height+1 != block.Height {
		return false
	}

	pow := blockchain.NewProofOfWork(block)
	if pow.Validate() == false {
		return false
	}

	return true
}
