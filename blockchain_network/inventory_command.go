package blockchain_network

import (
	"bytes"
	"encoding/gob"

	"example.com/blockchainApp/network"
)

const inventoryCmd = "inv"

const (
	itemTypeBlock = iota
	itemTypeTransaction
)

type inventoryPayload struct {
	Type     int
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

	return nil
}
