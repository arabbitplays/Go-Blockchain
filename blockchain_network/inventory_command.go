package blockchain_network

import (
	"bytes"
	"encoding/gob"
	"fmt"

	"example.com/blockchainApp/network"
)

const inventoryCmd = "inv"

const (
	itemTypeBlock = iota
	itemTypeTransaction
)

type inventoryPayload struct {
	ItemType int
	Items    [][]byte
	AddrFrom string
}

func (node *Node) SendInventoryCommand(receiver string, itemType int, items [][]byte) {
	payload := inventoryPayload{itemType, items, node.server.Address}
	request := network.Request{inventoryCmd, payload}
	node.server.SendCommand(receiver, &request)
}

func (node *Node) HandleInventoryCommand(data []byte) error {
	var buffer bytes.Buffer
	var payload inventoryPayload

	buffer.Write(data)
	dec := gob.NewDecoder(&buffer)
	err := dec.Decode(&payload)
	if err != nil {
		return err
	}

	fmt.Printf("Received inventory with %d items\n", len(payload.Items))

	if payload.ItemType == itemTypeBlock {
		node.blocksInTransit = payload.Items

		hash := payload.Items[0]
		// TODO load data from different nodes
		node.SendGetDataCommand(payload.AddrFrom, itemTypeBlock, hash)

		node.blocksInTransit = RemoveBytesFromList(node.blocksInTransit, hash)
	} else if payload.ItemType == itemTypeTransaction {
		// TODO handle multple transactions here
		txID := payload.Items[0]
		if node.memPool.Contains(txID) == false {
			node.SendGetDataCommand(payload.AddrFrom, itemTypeBlock, txID)
		}
	}

	return nil
}
