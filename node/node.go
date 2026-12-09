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

func NewNode(dataDir string, nodeID string, miningAddress blockchain.BlockchainAddress) (*Node, error) {
	return NewNodeWithPrimary(dataDir, nodeID, miningAddress, DefaultPrimaryNode)
}

// NewNodeWithPrimary creates a node that uses primaryNode as its initial peer
// discovery seed. This keeps the default network layout stable while allowing
// tests to run an isolated cluster on different ports.
func NewNodeWithPrimary(dataDir string, nodeID string, miningAddress blockchain.BlockchainAddress, primaryNode string) (*Node, error) {
	if miningAddress != "" && !miningAddress.Validate() {
		return nil, fmt.Errorf("invalid mining address %q", miningAddress)
	}

	nodeAddress := fmt.Sprintf("localhost:%s", nodeID)
	server := network.NewServer(nodeAddress, connectionTimeout)

	bc, err := OpenOrCreateBlockchain(dataDir, nodeID)
	if err != nil {
		return nil, err
	}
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

	return &node, nil
}

func OpenOrCreateBlockchain(dataDir string, nodeID string) (*blockchain.Blockchain, error) {
	bc, err := blockchain.Open(dataDir, nodeID)
	if err == nil {
		return bc, nil
	}

	log.Printf("blockchain open failed for %s: %v", nodeID, err)
	switch {
	case errors.Is(err, bolt.ErrTimeout):
		return nil, fmt.Errorf("blockchain db is locked for %s: %w", nodeID, err)
	case errors.Is(err, fs.ErrPermission):
		return nil, fmt.Errorf("blockchain db permission error for %s: %w", nodeID, err)
	case errors.Is(err, syscall.ENOSPC), errors.Is(err, syscall.EDQUOT):
		return nil, fmt.Errorf("blockchain db storage error for %s: %w", nodeID, err)
	case errors.Is(err, blockchain.ErrBlockchainNotFound):
		// fall through to creation
	default:
		// likely corrupted/incomplete DB: quarantine and recreate
		if qErr := blockchain.Quarantine(dataDir, nodeID); qErr != nil {
			return nil, fmt.Errorf("quarantine blockchain db for %s: %w", nodeID, qErr)
		}
	}

	bc, err = blockchain.CreateFromGenesis(dataDir, nodeID)
	if err == nil {
		log.Printf("Created a new blockchain for node ID %s from genesis DB", nodeID)
		return bc, nil
	}
	if !errors.Is(err, blockchain.ErrGenesisNotFound) {
		log.Printf("failed to create blockchain from genesis for %s: %v", nodeID, err)
		// A failed genesis copy can leave a partial DB at the target path.
		if destroyErr := blockchain.Destroy(dataDir, nodeID); destroyErr != nil {
			log.Printf("failed to remove partial blockchain db for %s: %v", nodeID, destroyErr)
		}
	}

	opt := blockchain.NewDefaultOptions()
	bc, err = blockchain.Create(dataDir, nodeID, opt)
	if err != nil {
		return nil, err
	}
	if storeErr := bc.StoreAsGenesisDB(dataDir, nodeID); storeErr != nil {
		log.Printf("failed to store genesis DB for %s: %v", nodeID, storeErr)
	}
	log.Printf("Created a new blockchain for node ID %s", nodeID)
	return bc, nil
}

func (node *Node) Run() {
	node.server.Start()
	defer func() {
		if err := node.Close(); err != nil {
			log.Printf("close node: %v", err)
		}
	}()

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

func (node *Node) Close() error {
	node.server.Stop()
	if node.blockTransitWorker != nil {
		node.blockTransitWorker.Stop()
	}
	if node.transactionTransitWorker != nil {
		node.transactionTransitWorker.Stop()
	}
	if node.miningWorker != nil {
		node.miningWorker.Stop()
	}
	return node.ledger.Blockchain.Close()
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
