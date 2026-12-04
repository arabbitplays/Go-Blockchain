package blockchain_network

import (
	"fmt"
	"log"

	"example.com/blockchainApp/blockchain"
	"example.com/blockchainApp/network"
)

type Node struct {
	nodeID        string
	server        *network.Server
	knownNodes    []string
	miningAddress string

	blockchain      *blockchain.Blockchain
	blocksInTransit [][]byte
	memPool         *blockchain.MemoryPool
}

func NewNode(nodeID string, miningAddress string) *Node {
	if miningAddress != "" && !blockchain.ValidateAddress(miningAddress) {
		log.Panicf("Invalid mining address %q", miningAddress)
	}

	nodeAddress := fmt.Sprintf("localhost:%s", nodeID)
	server := network.NewServer(nodeAddress)

	knownNodes := []string{"localhost:3000"}
	bc := blockchain.Open(nodeID)

	node := Node{nodeID, server, knownNodes, miningAddress, bc, [][]byte{}, blockchain.NewMemoryPool()}

	server.RegisterHandler(versionCmd, node.HandleVersionCommand)
	server.RegisterHandler(getBlocksCmd, node.HandleGetBlocksCommand)
	server.RegisterHandler(inventoryCmd, node.HandleInventoryCommand)
	server.RegisterHandler(getDataCmd, node.HandleGetDataCommand)
	server.RegisterHandler(blockCmd, node.HandleBlockCommand)
	server.RegisterHandler(transactionCmd, node.HandleTransactionCommand)

	return &node
}

func (node *Node) Run() {
	node.server.Start()
	defer node.Close()

	if node.server.Address != node.knownNodes[0] {
		node.SendVersionCommand(node.knownNodes[0])
	}

	node.server.Listen()
}

func (node *Node) Close() {
	node.server.Stop()
	node.blockchain.Close()
}

func (node *Node) nodeIsKnown(address string) bool {
	for _, knownNode := range node.knownNodes {
		if knownNode == address {
			return true
		}
	}
	return false
}
