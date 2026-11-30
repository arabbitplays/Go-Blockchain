package blockchain_network

import (
	"fmt"

	"example.com/blockchainApp/blockchain"
	"example.com/blockchainApp/network"
)

type Node struct {
	nodeID     string
	server     *network.Server
	knownNodes []string
	blockchain *blockchain.Blockchain
}

func NewNode(nodeID string) *Node {
	nodeAddress := fmt.Sprintf("localhost:%s", nodeID)
	server := network.NewServer(nodeAddress)

	knownNodes := []string{"localhost:3000"}
	blockchain := blockchain.Open(nodeID)

	node := Node{nodeID, server, knownNodes, blockchain}

	server.RegisterHandler(versionCmd, node.HandleVersionCommand)
	server.RegisterHandler(getBlocksCmd, node.HandleGetBlocksCommand)
	server.RegisterHandler(inventoryCmd, node.HandleInventoryCommand)

	return &node
}

func (node *Node) Run() {
	node.server.Start()
	defer node.server.Stop()

	if node.server.Address != node.knownNodes[0] {
		node.SendVersionCommand(node.knownNodes[0])
	}

	node.server.Listen()
}

func (node *Node) nodeIsKnown(address string) bool {
	for _, knownNode := range node.knownNodes {
		if knownNode == address {
			return true
		}
	}
	return false
}
