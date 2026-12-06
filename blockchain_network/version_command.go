package blockchain_network

import (
	"fmt"

	"example.com/blockchainApp/network"
	"example.com/blockchainApp/util"
)

const versionCmd = "version"
const currentVersion = 1

type versionPayload struct {
	Version    int
	BestHeight int
	AddrFrom   string
}

func (node *Node) SendVersionCommand(receiver string) {
	bestHeight := node.blockchain.GetHeight()
	fmt.Printf("Height: %d\n", bestHeight)
	payload := versionPayload{currentVersion, bestHeight, node.server.Address}
	request := network.Request{Command: versionCmd, Data: payload}
	node.server.SendCommand(receiver, &request)
}

func (node *Node) HandleVersionCommand(data []byte) error {
	payload, err := util.GobDecode[versionPayload](data)
	if err != nil {
		return err
	}

	myBestHeight := node.blockchain.GetHeight()
	if myBestHeight < payload.BestHeight {
		node.SendGetBlocksCommand(payload.AddrFrom)
	} else if payload.BestHeight < myBestHeight {
		node.SendVersionCommand(payload.AddrFrom)
	}

	if !node.nodeIsKnown(payload.AddrFrom) {
		node.knownNodes = append(node.knownNodes, payload.AddrFrom)
	}

	return nil
}
