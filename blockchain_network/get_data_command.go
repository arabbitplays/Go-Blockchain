package blockchain_network

import (
	"fmt"

	"example.com/blockchainApp/network"
	"example.com/blockchainApp/util"
)

const getDataCmd = "getdata"

type getDataPayload struct {
	ItemType int
	ItemID   []byte
	AddrFrom string
}

func (node *Node) SendGetDataCommand(receiver string, itemType int, itemID []byte) {
	payload := getDataPayload{itemType, itemID, node.server.Address}
	request := network.Request{Command: getDataCmd, Data: payload}
	node.server.SendCommand(receiver, &request)
}

func (node *Node) HandleGetDataCommand(data []byte) error {
	payload, err := util.GobDecode[getDataPayload](data)
	if err != nil {
		return err
	}

	switch payload.ItemType {
	case itemTypeBlock:
		block, err := node.ledger.Blockchain.GetBlock(payload.ItemID)
		if err != nil {
			return err
		}
		node.SendBlockCommand(payload.AddrFrom, block)
	case itemTypeTransaction:
		tx, err := node.ledger.MemoryPool.Get(payload.ItemID)
		if err != nil {
			return err
		}
		node.SendTransactionCommand(payload.AddrFrom, tx)

	default:
		fmt.Printf("Unknown item type %d", payload.ItemType)
	}
	return nil
}
