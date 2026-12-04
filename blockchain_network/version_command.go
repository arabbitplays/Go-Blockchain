package blockchain_network

import (
	"bytes"
	"encoding/gob"
	"fmt"

	"example.com/blockchainApp/network"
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
	var buffer bytes.Buffer
	var payload versionPayload

	buffer.Write(data)
	dec := gob.NewDecoder(&buffer)
	err := dec.Decode(&payload)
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
