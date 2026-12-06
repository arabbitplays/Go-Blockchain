package blockchain_client

type MinerNode struct {
	service *BlockchainService
}

func NewMinerNode(service *BlockchainService) *MinerNode {
	return &MinerNode{service: service}
}

func (node *MinerNode) Run() {
	node.service.Run()
}
