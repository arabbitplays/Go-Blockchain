package node

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"syscall"
	"time"

	"example.com/blockchainApp/blockchain"
	"example.com/blockchainApp/network"
	"example.com/blockchainApp/sync"
	"github.com/boltdb/bolt"
)

const (
	NodeTypeFull  = "full"
	NodeTypeMiner = "miner"
)

const (
	connectionTimeout  = 10 * time.Second
	DefaultPrimaryNode = "localhost:3000"
)

type Node struct {
	nodeID        string
	server        *network.Server
	KnownNodes    sync.ConcurrentSlice[string]
	miningAddress blockchain.BlockchainAddress

	ledger *blockchain.Ledger

	blockTransitWorker       *TransitWorker
	transactionTransitWorker *TransitWorker
	miningWorker             *MiningWorker
}

func NewNode(dataDir string, nodeID string, miningAddress blockchain.BlockchainAddress) *Node {
	return NewNodeWithPrimary(dataDir, nodeID, miningAddress, DefaultPrimaryNode)
}

// NewNodeWithPrimary creates a node that uses primaryNode as its initial peer
// discovery seed. This keeps the default network layout stable while allowing
// tests to run an isolated cluster on different ports.
func NewNodeWithPrimary(dataDir string, nodeID string, miningAddress blockchain.BlockchainAddress, primaryNode string) *Node {
	if miningAddress != "" && !miningAddress.Validate() {
		log.Panicf("Invalid mining address %q", miningAddress)
	}

	nodeAddress := fmt.Sprintf("localhost:%s", nodeID)
	server := network.NewServer(nodeAddress, connectionTimeout)

	bc := OpenOrCreateBlockchain(dataDir, nodeID)
	ledger := blockchain.NewLedger(bc)

	node := Node{
		nodeID:        nodeID,
		server:        server,
		miningAddress: miningAddress,
		ledger:        ledger,
	}
	if primaryNode == "" {
		primaryNode = DefaultPrimaryNode
	}
	node.KnownNodes.Append(primaryNode)

	node.blockTransitWorker = NewTransitWorker(3, itemTypeBlock, node.SendGetDataCommand)
	node.transactionTransitWorker = NewTransitWorker(3, itemTypeTransaction, node.SendGetDataCommand)

	if miningAddress != "" {
		miningWorker := NewMiningWorker(3, miningAddress, node.ledger, node.BroadcastBlock)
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

	log.Printf("blockchain open failed for %s: %v", nodeID, err)
	switch {
	case errors.Is(err, bolt.ErrTimeout):
		log.Panicf("blockchain db is locked for %s: %v", nodeID, err)
	case errors.Is(err, fs.ErrPermission):
		log.Panicf("blockchain db permission error for %s: %v", nodeID, err)
	case errors.Is(err, syscall.ENOSPC), errors.Is(err, syscall.EDQUOT):
		log.Panicf("blockchain db storage error for %s: %v", nodeID, err)
	case errors.Is(err, blockchain.ErrBlockchainNotFound):
		// fall through to creation
	default:
		// likely corrupted/incomplete DB: quarantine and recreate
		blockchain.Quarantine(dataDir, nodeID)
	}

	bc, err = blockchain.CreateFromGenesis(dataDir, nodeID)
	if err == nil {
		log.Printf("Created a new blockchain for node ID %s from genesis DB\n", nodeID)
		return bc
	}
	if !errors.Is(err, blockchain.ErrGenesisNotFound) {
		log.Printf("failed to create blockchain from genesis for %s: %v", nodeID, err)
		// A failed genesis copy can leave a partial DB at the target path.
		blockchain.Destroy(dataDir, nodeID)
	}

	opt := blockchain.NewDefaultOptions()
	bc, err = blockchain.Create(dataDir, nodeID, opt)
	if err == nil {
		bc.StoreAsGenesisDB(dataDir, nodeID)
		log.Printf("Created a new blockchain for node ID %s\n", nodeID)
		return bc
	}
	log.Panic(err)
	return nil
}

func (node *Node) Run() {
	node.server.Start()
	defer node.Close()

	go node.blockTransitWorker.Run()
	go node.transactionTransitWorker.Run()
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
	node.ledger.Blockchain.Close()
}

func (node *Node) Ledger() *blockchain.Ledger {
	return node.ledger
}

func (node *Node) Blockchain() *blockchain.Blockchain {
	return node.ledger.Blockchain
}

func (node *Node) MemPool() *blockchain.MemoryPool {
	return node.ledger.MemoryPool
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

func (node *Node) sendCommand(address string, request *network.Request) {
	err := node.server.SendCommand(address, request)

	if err != nil {
		if errors.Is(err, network.ErrAddressUnavailable) {
			node.removePeerNode(address)
			return
		}
		log.Printf("Error sending %s to %s: %v", request.Command, address, err)
	}
}

func (node *Node) removePeerNode(address string) {
	node.KnownNodes.Delete(func(x string) bool {
		return x == address
	})
}
