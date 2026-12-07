package blockchain_client

import (
	"example.com/blockchainApp/blockchain_network"
)

// NodeService exposes information about the running node.
type NodeService struct {
	node *blockchain_network.Node
}

func NewNodeService(node *blockchain_network.Node) *NodeService {
	return &NodeService{node: node}
}

// GetType returns the node type: full or miner.
func (service *NodeService) GetType() string {
	if service.node == nil {
		return blockchain_network.NodeTypeFull
	}

	return service.node.Type()
}

// GetNodeAddresses returns the addresses of all nodes this node knows about.
func (service *NodeService) GetNodeAddresses() []string {
	if service.node == nil {
		return []string{}
	}

	return service.node.NodeAddresses()
}
