package client

import (
	"errors"
	"fmt"

	"example.com/blockchainApp/blockchain"
	"example.com/blockchainApp/node"
)

type BlockchainService struct {
	dataDir   string
	nodeID    string
	ledger    *blockchain.Ledger
	node      *node.Node
	addresses *AddressService
	wallets   *WalletService
}

func NewBlockchainService(dataDir string, nodeID string, node *node.Node) (*BlockchainService, error) {
	addresses, err := NewAddressService(dataDir)
	if err != nil {
		return nil, err
	}

	wallets, err := NewWalletService(dataDir, nodeID, addresses)
	if err != nil {
		return nil, err
	}

	return newBlockchainService(dataDir, nodeID, node, addresses, wallets), nil
}

func newBlockchainService(dataDir string, nodeID string, node *node.Node, addresses *AddressService, wallets *WalletService) *BlockchainService {
	return &BlockchainService{
		dataDir:   dataDir,
		nodeID:    nodeID,
		ledger:    node.Ledger(),
		node:      node,
		addresses: addresses,
		wallets:   wallets,
	}
}

func (service *BlockchainService) Balance(address string) (int, error) {
	address = service.addresses.Resolve(address)

	if !blockchain.ValidateAddress(address) {
		return 0, fmt.Errorf("address %q is not valid", address)
	}

	publicKeyHash := blockchain.GetPubKeyHashFromAddress([]byte(address))
	unspentOutputs, err := service.ledger.FindUnspentOutputs(publicKeyHash)
	if err != nil {
		return 0, err
	}

	balance := 0
	for _, out := range unspentOutputs {
		balance += out.Value
	}

	return balance, nil
}

// ChainBlock pairs a block with its proof-of-work result for display.
type ChainBlock struct {
	Block            *blockchain.Block
	ProofOfWorkValid bool
}

func (service *BlockchainService) Blocks() []ChainBlock {
	var blocks []ChainBlock
	iter := service.ledger.Blockchain.Iterator()

	for {
		block := iter.Next()
		blocks = append(blocks, ChainBlock{
			Block:            block,
			ProofOfWorkValid: service.ledger.Blockchain.VerifyProofOfWork(block),
		})

		if len(block.PrevBlockHash) == 0 {
			break
		}
	}

	return blocks
}

func (service *BlockchainService) ReindexUTXO() error {
	return service.ledger.ReindexUTXO()
}

func (service *BlockchainService) Send(from string, to string, amount int) error {
	if service.node == nil {
		return fmt.Errorf("send requires a running node")
	}

	from = service.addresses.Resolve(from)
	to = service.addresses.Resolve(to)

	wallet, err := service.wallets.get(from)
	if err != nil {
		if errors.Is(err, ErrWalletNotFound) {
			return fmt.Errorf("address %q is not a wallet on this node", from)
		}
		return fmt.Errorf("fetching wallet: %v", err)
	}

	tx, err := blockchain.NewUTXOTransaction(wallet, to, amount, service.ledger.Blockchain)
	if err != nil {
		return err
	}

	service.ledger.MemoryPool.Add(tx)
	service.node.BroadcastTransaction(tx, []string{})
	return nil
}
