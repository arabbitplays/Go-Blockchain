package blockchain_network

import (
	"fmt"
	"slices"

	"example.com/blockchainApp/network"
	"example.com/blockchainApp/util"
)

const addressCmd = "address"

type addressPayload struct {
	Addresses []string
	AddrFrom  string
}

func (node *Node) SendAddressCommand(receiver string, addresses []string) {
	payload := addressPayload{addresses, node.server.Address}
	request := network.Request{Command: addressCmd, Data: payload}
	node.server.SendCommand(receiver, &request)
}

func (node *Node) HandleAddressCommand(data []byte) error {
	payload, err := util.GobDecode[addressPayload](data)
	if err != nil {
		return err
	}

	validAddr := node.filterOutInvalidAddresses(payload.Addresses)
	added := node.KnownNodes.AppendUnique(validAddr...)
	if len(added) == 0 {
		return nil
	}

	fmt.Printf("Received %d new addresses\n", len(added))

	node.broadcastAddresses(added, []string{payload.AddrFrom})

	for _, addr := range added {
		node.SendVersionCommand(addr)
	}

	return nil
}

func (node *Node) broadcastAddresses(addresses []string, addrBlacklist []string) {
	if len(addresses) == 0 {
		return
	}

	for _, addr := range node.NodeAddresses() {
		if addr == node.server.Address || slices.Contains(addrBlacklist, addr) {
		}

		node.SendAddressCommand(addr, addresses)
	}
}

func (node *Node) filterOutInvalidAddresses(addresses []string) []string {
	var unknownAddr []string
	for _, addr := range addresses {
		if addr == "" || addr == node.server.Address {
			continue
		}
		unknownAddr = append(unknownAddr, addr)
	}
	return unknownAddr
}
