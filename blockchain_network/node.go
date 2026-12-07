package blockchain_network

import (
	"fmt"
	"log"

	"example.com/blockchainApp/blockchain"
	"example.com/blockchainApp/network"
	"example.com/blockchainApp/sync"
	"example.com/blockchainApp/util"
)

const (
	NodeTypeFull  = "full"
	NodeTypeMiner = "miner"
)

type Node struct {
	nodeID        string
	server        *network.Server
	KnownNodes    sync.ConcurrentSlice[string]
	miningAddress string

	blockchain *blockchain.Blockchain
	utxoSet    *blockchain.UTXOSet
	memPool    *blockchain.MemoryPool

	transitWorker *TransitWorker
	miningWorker  *MiningWorker
}

func NewNode(dataDir string, nodeID string, miningAddress string) *Node {
	if miningAddress != "" && !blockchain.ValidateAddress(miningAddress) {
		log.Panicf("Invalid mining address %q", miningAddress)
	}

	nodeAddress := fmt.Sprintf("localhost:%s", nodeID)
	server := network.NewServer(nodeAddress)

	bc := OpenOrCreateBlockchain(dataDir, nodeID)
	utxoSet := blockchain.NewUTXOSet(bc)

	memPool := blockchain.NewMemoryPool(bc, utxoSet)

	node := Node{
		nodeID:        nodeID,
		server:        server,
		miningAddress: miningAddress,
		blockchain:    bc,
		utxoSet:       utxoSet,
		memPool:       memPool,
	}
	node.KnownNodes.Append("localhost:3000")

	transitWorker := NewTransitWorker(3, node.SendGetDataCommand)
	node.transitWorker = transitWorker

	if miningAddress != "" {
		miningWorker := NewMiningWorker(3, miningAddress, bc, memPool, node.BroadcastBlock)
		node.miningWorker = miningWorker
	}

	server.RegisterHandler(versionCmd, node.HandleVersionCommand)
	server.RegisterHandler(versionAckCmd, node.HandleVersionAckCommand)
	server.RegisterHandler(addressCmd, node.HandleAddressCommand)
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
	if node.miningWorker != nil {
		go node.miningWorker.Run()
	}

	if primary := node.PrimaryNode(); primary != "" && node.server.Address != primary {
		node.SendVersionCommand(primary)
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

func (node *Node) MemPool() *blockchain.MemoryPool {
	return node.memPool
}

func (node *Node) NodeAddresses() []string {
	return node.KnownNodes.Snapshot()
}

// Type reports whether the node runs as a full node or a miner.
func (node *Node) Type() string {
	if node.miningAddress != "" {
		return NodeTypeMiner
	}
	return NodeTypeFull
}

// PrimaryNode returns the hard coded main node
func (node *Node) PrimaryNode() string {
	primary, ok := node.KnownNodes.Get(0)
	if !ok {
		log.Panic("No main node is set")
	}
	return primary
}
