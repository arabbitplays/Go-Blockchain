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
	node.sendCommand(receiver, &request)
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
	if _, err = node.ledger.Blockchain.GetBlock(block.Hash); err == nil {
		node.blockTransitWorker.Confirm(block.Hash)
		return nil
	}

	fmt.Printf("Received new block %s\n", hex.EncodeToString(block.Hash))

	if node.ledger.Blockchain.VerifyNextBlock(block) {
		err := node.ledger.AcceptBlock(block)
		if err != nil {
			return err
		}
		node.blockTransitWorker.Confirm(block.Hash)
		node.BroadcastBlock(block, []string{})
	}

	return nil
}
