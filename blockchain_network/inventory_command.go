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
		node.blocksInTransit = append(node.blocksInTransit, unknownBlocks...)
		node.RequestNextBlockInTransit(payload.AddrFrom)
	} else if payload.ItemType == itemTypeTransaction {
		unknownTransactions := filterOutKnownTransactions(node.memPool, payload.Items)
		node.transactionsInTransit = append(node.transactionsInTransit, unknownTransactions...)
		node.RequestNextTransactionInTransit(payload.AddrFrom)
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

func (node *Node) RequestNextBlockInTransit(address string) {
	if len(node.blocksInTransit) == 0 {
		return
	}

	hash := node.blocksInTransit[0]
	// TODO load data from different nodes
	node.SendGetDataCommand(address, itemTypeBlock, hash)

	node.blocksInTransit = node.blocksInTransit[1:]
}

func (node *Node) RequestNextTransactionInTransit(address string) {
	if len(node.transactionsInTransit) == 0 {
		return
	}

	hash := node.transactionsInTransit[0]
	node.SendGetDataCommand(address, itemTypeTransaction, hash)

	node.transactionsInTransit = node.transactionsInTransit[1:]
}
