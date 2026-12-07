package blockchain_network

import (
	"fmt"
	"slices"

	"example.com/blockchainApp/blockchain"
	"example.com/blockchainApp/network"
	"example.com/blockchainApp/util"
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
	payload, err := util.GobDecode[inventoryPayload](data)
	if err != nil {
		return err
	}

	fmt.Printf("Received inventory with %d items\n", len(payload.Items))

	if payload.ItemType == itemTypeBlock {
		unknownBlocks := filterOutKnownBlocks(node.ledger.Blockchain, payload.Items)
		node.transitWorker.AddBlocks(payload.AddrFrom, unknownBlocks)
	} else if payload.ItemType == itemTypeTransaction {
		unknownTransactions := filterOutKnownTransactions(node.ledger.MemoryPool, payload.Items)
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

func (node *Node) BroadcastBlock(block *blockchain.Block, addrBlacklist []string) {
	for _, address := range node.NodeAddresses() {
		if address != node.server.Address && slices.Contains(addrBlacklist, address) == false {
			node.SendInventoryCommand(address, itemTypeBlock, [][]byte{block.Hash})
		}
	}
}

func (node *Node) BroadcastTransaction(tx *blockchain.Transaction, addrBlacklist []string) {
	for _, address := range node.NodeAddresses() {
		if address != node.server.Address && slices.Contains(addrBlacklist, address) == false {
			node.SendInventoryCommand(address, itemTypeTransaction, [][]byte{tx.ID})
		}
	}
}
