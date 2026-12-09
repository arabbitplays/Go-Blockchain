package client

import (
	"example.com/blockchainApp/node"
)

// NodeService exposes information about the running node.
type NodeService struct {
	node *node.Node
}

func NewNodeService(node *node.Node) *NodeService {
	return &NodeService{node: node}
}

// GetType returns the node type: full or miner.
func (service *NodeService) GetType() string {
	if service.node == nil {
		return node.NodeTypeFull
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
