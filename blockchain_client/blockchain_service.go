package blockchain_client

import (
	"fmt"

	"example.com/blockchainApp/blockchain"
	"example.com/blockchainApp/blockchain_network"
)

type BlockchainService struct {
	dataDir    string
	nodeID     string
	blockchain *blockchain.Blockchain
	utxoSet    *blockchain.UTXOSet
	memPool    *blockchain.MemoryPool
	node       *blockchain_network.Node
	addresses  *AddressService
}

func NewBlockchainService(dataDir string, nodeID string, node *blockchain_network.Node) *BlockchainService {
	return newBlockchainService(dataDir, nodeID, node, NewAddressService(dataDir, nodeID))
}

func newBlockchainService(dataDir string, nodeID string, node *blockchain_network.Node, addresses *AddressService) *BlockchainService {
	return &BlockchainService{
		dataDir:    dataDir,
		nodeID:     nodeID,
		blockchain: node.Blockchain(),
		utxoSet:    node.UTXOSet(),
		memPool:    node.MemPool(),
		node:       node,
		addresses:  addresses,
	}
}

func (service *BlockchainService) Balance(address string) (int, error) {
	address = service.addresses.Resolve(address)

	if !blockchain.ValidateAddress(address) {
		return 0, fmt.Errorf("address %q is not valid", address)
	}

	publicKeyHash := blockchain.GetPubKeyHashFromAddress([]byte(address))
	unspentOutputs, err := service.utxoSet.FindUnspentOutputs(publicKeyHash)
	if err != nil {
		return 0, err
	}

	balance := 0
	for _, out := range unspentOutputs {
		balance += out.Value
	}

	return balance, nil
}

func (service *BlockchainService) Addresses() []string {
	walletRepo := blockchain.NewWalletRepo(service.dataDir, service.nodeID)
	return walletRepo.GetAddresses()
}

func (service *BlockchainService) CreateWallet() string {
	walletRepo := blockchain.NewWalletRepo(service.dataDir, service.nodeID)
	wallet := walletRepo.CreateNewWallet()

	return string(wallet.GetAddress())
}

// HasWallet reports whether address or its alias belongs to this node's wallet.
func (service *BlockchainService) HasWallet(address string) bool {
	resolved := service.addresses.Resolve(address)
	for _, walletAddress := range service.Addresses() {
		if walletAddress == resolved {
			return true
		}
	}

	return false
}

// ChainBlock pairs a block with its proof-of-work result for display.
type ChainBlock struct {
	Block            *blockchain.Block
	ProofOfWorkValid bool
}

func (service *BlockchainService) Blocks() []ChainBlock {
	var blocks []ChainBlock
	iter := service.blockchain.Iterator()

	for {
		block := iter.Next()
		blocks = append(blocks, ChainBlock{
			Block:            block,
			ProofOfWorkValid: service.blockchain.VerifyProofOfWork(block),
		})

		if len(block.PrevBlockHash) == 0 {
			break
		}
	}

	return blocks
}

func (service *BlockchainService) ReindexUTXO() error {
	return service.utxoSet.Reindex()
}

func (service *BlockchainService) Send(from string, to string, amount int) error {
	if service.node == nil {
		return fmt.Errorf("send requires a running node")
	}

	from = service.addresses.Resolve(from)
	to = service.addresses.Resolve(to)

	walletRepo := blockchain.NewWalletRepo(service.dataDir, service.nodeID)
	wallet := walletRepo.GetWallet(from)
	tx, err := blockchain.NewUTXOTransaction(&wallet, to, amount, service.blockchain)
	if err != nil {
		return err
	}

	service.memPool.Add(tx)
	service.node.BroadcastTransaction(tx, []string{})
	return nil
}
