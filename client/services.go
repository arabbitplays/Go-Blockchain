package client

import (
	"example.com/blockchainApp/node"
)

// Services groups the services exposed through the console and REST API.
type Services struct {
	Blockchain *BlockchainService
	Addresses  *AddressService
	Nodes      *NodeService
}

func NewServices(dataDir string, nodeID string, node *node.Node) (*Services, error) {
	addresses, err := NewAddressService(dataDir, nodeID)
	if err != nil {
		return nil, err
	}

	return &Services{
		Blockchain: newBlockchainService(dataDir, nodeID, node, addresses),
		Addresses:  addresses,
		Nodes:      NewNodeService(node),
	}, nil
}
