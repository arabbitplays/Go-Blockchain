package blockchain_network

import (
	"bytes"
	"encoding/gob"
	"fmt"

	"example.com/blockchainApp/blockchain"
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
	request := network.Request{Command: inventoryCmd, Data: payload}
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
		unknownBlocks := filterOutKnownBlocks(node.blockchain, payload.Items)
		node.transitWorker.AddBlocks(payload.AddrFrom, unknownBlocks)
	} else if payload.ItemType == itemTypeTransaction {
		unknownTransactions := filterOutKnownTransactions(node.memPool, payload.Items)
		node.transitWorker.AddTransactions(payload.AddrFrom, unknownTransactions)
	}

	return nil
}

func filterOutKnownBlocks(bc *blockchain.Blockchain, block_hashes [][]byte) [][]byte {
	var unknownBlocks [][]byte
	for _, hash := range block_hashes {
		_, err := bc.GetBlock(hash)
		if err != nil {
			unknownBlocks = append(unknownBlocks, hash)
		}
	}
	return unknownBlocks
}

func filterOutKnownTransactions(memPool *blockchain.MemoryPool, transactionIDs [][]byte) [][]byte {
	var unknownTransactions [][]byte
	for _, id := range transactionIDs {
		if memPool.Contains(id) == false {
			unknownTransactions = append(unknownTransactions, id)
		}
	}
	return unknownTransactions
}
