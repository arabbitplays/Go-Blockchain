package blockchain_network

import (
	"bytes"
	"encoding/gob"

	"example.com/blockchainApp/network"
)

const getBlocksCmd = "getblocks"

type getBlocksPayload struct {
	AddrFrom string
}

func (node *Node) SendGetBlocksCommand(receiver string) {
	payload := getBlocksPayload{node.server.Address}
	request := network.Request{Command: getBlocksCmd, Data: payload}
	node.server.SendCommand(receiver, &request)
}

func (node *Node) HandleGetBlocksCommand(data []byte) error {
	var buffer bytes.Buffer
	var payload getBlocksPayload

	buffer.Write(data)
	dec := gob.NewDecoder(&buffer)
	err := dec.Decode(&payload)
	if err != nil {
		return err
	}

	blockHashes := node.blockchain.GetBlockHashes()
	blockHashes = reverseArray(blockHashes)
	node.SendInventoryCommand(payload.AddrFrom, itemTypeBlock, blockHashes)

	return nil
}
