package blockchain_network

type MinerNode struct {
	node          *Node
	miningAddress string
}

func NewMinerNode(nodeID string, miningAddress string) *MinerNode {
	node := NewNode(nodeID, miningAddress)
	return &MinerNode{node, miningAddress}
}

func (node *MinerNode) Run() {
	node.node.Run()
}
