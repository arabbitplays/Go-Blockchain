package blockchain_network

type MinerNode struct {
	node          *Node
	miningAddress string
}

func NewMinerNode(dataDir string, nodeID string, miningAddress string) *MinerNode {
	node := NewNode(dataDir, nodeID, miningAddress)
	return &MinerNode{node, miningAddress}
}

func (node *MinerNode) Run() {
	node.node.Run()
}
