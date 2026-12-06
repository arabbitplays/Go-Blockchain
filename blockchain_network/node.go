package blockchain_network

import (
	"fmt"
	"log"

	"example.com/blockchainApp/blockchain"
	"example.com/blockchainApp/network"
	"example.com/blockchainApp/util"
)

type Node struct {
	nodeID        string
	server        *network.Server
	KnownNodes    []string
	miningAddress string

	blockchain *blockchain.Blockchain
	utxoSet    *blockchain.UTXOSet
	memPool    *blockchain.MemoryPool

	transitWorker *TransitWorker
}

func NewNode(dataDir string, nodeID string, miningAddress string) *Node {
	if miningAddress != "" && !blockchain.ValidateAddress(miningAddress) {
		log.Panicf("Invalid mining address %q", miningAddress)
	}

	nodeAddress := fmt.Sprintf("localhost:%s", nodeID)
	server := network.NewServer(nodeAddress)

	bc := OpenOrCreateBlockchain(dataDir, nodeID)
	utxoSet := blockchain.NewUTXOSet(bc)

	node := Node{
		nodeID:        nodeID,
		server:        server,
		KnownNodes:    []string{"localhost:3000"},
		miningAddress: miningAddress,
		blockchain:    bc,
		utxoSet:       utxoSet,
		memPool:       blockchain.NewMemoryPool(bc, utxoSet),
	}

	transitWorker := NewTransitWorker(3, node.SendGetDataCommand)
	node.transitWorker = transitWorker

	server.RegisterHandler(versionCmd, node.HandleVersionCommand)
	server.RegisterHandler(getBlocksCmd, node.HandleGetBlocksCommand)
	server.RegisterHandler(inventoryCmd, node.HandleInventoryCommand)
	server.RegisterHandler(getDataCmd, node.HandleGetDataCommand)
	server.RegisterHandler(blockCmd, node.HandleBlockCommand)
	server.RegisterHandler(transactionCmd, node.HandleTransactionCommand)

	return &node
}

func OpenOrCreateBlockchain(dataDir string, nodeID string) *blockchain.Blockchain {
	bc, err := blockchain.Open(dataDir, nodeID)
	if err == nil {
		return bc
	}

	bc, err = blockchain.CreateFromGenesis(dataDir, nodeID)
	if err == nil {
		log.Printf("Created a new blockchain for node ID %s from genesis DB\n", nodeID)
		return bc
	}

	opt := blockchain.NewOptions()
	bc, err = blockchain.Create(dataDir, nodeID, opt)
	if err == nil {
		if _, copyErr := util.CopyFile(blockchain.DBFilePath(dataDir, nodeID), blockchain.GenesisDBFilePath(dataDir)); copyErr != nil {
			log.Printf("Failed to create genesis DB: %v", copyErr)
		} else {
			log.Println("Created a genesis DB")
		}
		log.Printf("Created a new blockchain for node ID %s\n", nodeID)
		return bc
	}
	log.Panic(err)
	return nil
}

func (node *Node) Run() {
	node.server.Start()
	defer node.Close()

	go node.transitWorker.Run()

	if node.server.Address != node.KnownNodes[0] {
		node.SendVersionCommand(node.KnownNodes[0])
	}

	node.server.Listen()
}

func (node *Node) Close() {
	node.server.Stop()
	node.blockchain.Close()
}

func (node *Node) Blockchain() *blockchain.Blockchain {
	return node.blockchain
}

func (node *Node) UTXOSet() *blockchain.UTXOSet {
	return node.utxoSet
}

func (node *Node) nodeIsKnown(address string) bool {
	for _, knownNode := range node.KnownNodes {
		if knownNode == address {
			return true
		}
	}
	return false
}
