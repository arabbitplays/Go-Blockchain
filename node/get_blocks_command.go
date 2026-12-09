package node

import (
	"example.com/blockchainApp/network"
	"example.com/blockchainApp/util"
)

const getBlocksCmd = "getblocks"

type getBlocksPayload struct {
	AddrFrom string
}

func (node *Node) SendGetBlocksCommand(receiver string) {
	payload := getBlocksPayload{node.server.Address}
	request := network.Request{Command: getBlocksCmd, Data: payload}
	node.sendCommand(receiver, &request)
}

func (node *Node) HandleGetBlocksCommand(data []byte) error {
	payload, err := util.GobDecode[getBlocksPayload](data)
	if err != nil {
		return err
	}

	blockHashes, err := node.ledger.Blockchain.GetBlockHashes()
	if err != nil {
		return err
	}
	blockHashes = util.ReverseSlice(blockHashes)
	node.SendInventoryCommand(payload.AddrFrom, itemTypeBlock, blockHashes)

	return nil
}
