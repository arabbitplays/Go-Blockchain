package blockchain_network

import (
	"example.com/blockchainApp/network"
	"example.com/blockchainApp/util"
)

const versionAckCmd = "verack"

type versionAckPayload struct {
	AddrFrom string
}

func (node *Node) SendVersionAckCommand(receiver string) {
	payload := versionAckPayload{node.server.Address}
	request := network.Request{Command: versionAckCmd, Data: payload}
	node.server.SendCommand(receiver, &request)
}

func (node *Node) HandleVersionAckCommand(data []byte) error {
	_, err := util.GobDecode[versionAckPayload](data)
	return err
}
