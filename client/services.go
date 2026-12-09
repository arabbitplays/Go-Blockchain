package client

import (
	"example.com/blockchainApp/node"
)

// Services groups the services exposed through the console and REST API.
type Services struct {
	Blockchain *BlockchainService
	Addresses  *AddressService
	Wallets    *WalletService
	Nodes      *NodeService
}

func NewServices(dataDir string, nodeID string, node *node.Node) (*Services, error) {
	addresses, err := NewAddressService(dataDir)
	if err != nil {
		return nil, err
	}

	wallets, err := NewWalletService(dataDir, nodeID, addresses)
	if err != nil {
		return nil, err
	}

	return &Services{
		Blockchain: newBlockchainService(dataDir, nodeID, node, addresses, wallets),
		Addresses:  addresses,
		Wallets:    wallets,
		Nodes:      NewNodeService(node),
	}, nil
}
