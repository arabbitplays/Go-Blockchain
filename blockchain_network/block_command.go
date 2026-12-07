package blockchain_network

import (
	"encoding/hex"
	"fmt"

	"example.com/blockchainApp/blockchain"
	"example.com/blockchainApp/network"
	"example.com/blockchainApp/util"
)

const blockCmd = "block"

type blockPayload struct {
	Block    []byte
	AddrFrom string
}

func (node *Node) SendBlockCommand(receiver string, block *blockchain.Block) {
	serializedBlock, err := util.GobEncode(block)
	if err != nil {
		fmt.Printf("Failed to send block %s\n", hex.EncodeToString(block.Hash))
		return
	}

	payload := blockPayload{serializedBlock, node.server.Address}
	request := network.Request{Command: blockCmd, Data: payload}
	node.server.SendCommand(receiver, &request)
}

func (node *Node) HandleBlockCommand(data []byte) error {
	payload, err := util.GobDecode[blockPayload](data)
	if err != nil {
		return err
	}

	block, err := util.GobDecode[blockchain.Block](payload.Block)
	if err != nil {
		return err
	}

	// check if the block is already known
	if _, err = node.blockchain.GetBlock(block.Hash); err == nil {
		return nil
	}

	fmt.Printf("Received new block %s\n", hex.EncodeToString(block.Hash))

	if node.blockchain.VerifyNextBlock(block) {
		node.blockchain.AddBlock(block)

		utxo := blockchain.NewUTXOSet(node.blockchain)
		utxo.Update(block) // TODO this is conditional once sidechains are allowed

		node.BroadcastBlock(block, []string{})
	}

	return nil
}
