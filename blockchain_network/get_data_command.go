package blockchain_network

import (
	"bytes"
	"encoding/gob"
	"fmt"

	"example.com/blockchainApp/network"
)

const getDataCmd = "getdata"

type getDataPayload struct {
	ItemType int
	ItemID   []byte
	AddrFrom string
}

func (node *Node) SendGetDataCommand(receiver string, itemType int, itemID []byte) {
	payload := getDataPayload{itemType, itemID, node.server.Address}
	request := network.Request{getDataCmd, payload}
	node.server.SendCommand(receiver, &request)
}

func (node *Node) HandleGetDataCommand(data []byte) error {
	var buffer bytes.Buffer
	var payload getDataPayload

	buffer.Write(data)
	dec := gob.NewDecoder(&buffer)
	err := dec.Decode(&payload)
	if err != nil {
		return err
	}

	fmt.Printf("Received get request %d", payload.ItemType)

	switch payload.ItemType {
	case itemTypeBlock:
		block, err := node.blockchain.GetBlock(payload.ItemID)
		if err != nil {
			return err
		}
		node.SendBlockCommand(payload.AddrFrom, block)
	case itemTypeTransaction:
		tx, err := node.memPool.Get(payload.ItemID)
		if err != nil {
			return err
		}
		node.SendTransactionCommand(payload.AddrFrom, tx)

	default:
		fmt.Printf("Unknown item type %d", payload.ItemType)
	}
	return nil
}
