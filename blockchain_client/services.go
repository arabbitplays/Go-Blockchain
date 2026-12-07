package blockchain_client

import (
	"example.com/blockchainApp/blockchain_network"
)

// Services groups the services exposed through the console and REST API.
type Services struct {
	Blockchain *BlockchainService
	Addresses  *AddressService
	Nodes      *NodeService
}

func NewServices(dataDir string, nodeID string, node *blockchain_network.Node) *Services {
	addresses := NewAddressService(dataDir, nodeID)

	return &Services{
		Blockchain: newBlockchainService(dataDir, nodeID, node, addresses),
		Addresses:  addresses,
		Nodes:      NewNodeService(node),
	}
}
