package blockchain_network

import (
	"encoding/hex"
	"fmt"

	"example.com/blockchainApp/blockchain"
	"example.com/blockchainApp/network"
	"example.com/blockchainApp/util"
)

const transactionCmd = "tx"

type transactionPayload struct {
	Transaction []byte
	AddrFrom    string
}

func (node *Node) SendTransactionCommand(receiver string, transaction *blockchain.Transaction) {
	serializedTransaction, err := util.GobEncode(transaction)
	if err != nil {
		fmt.Printf("Failed to send transaction %s\n", hex.EncodeToString(transaction.ID))
		return
	}

	payload := transactionPayload{serializedTransaction, node.server.Address}
	request := network.Request{Command: transactionCmd, Data: payload}
	node.sendCommand(receiver, &request)
}

func (node *Node) HandleTransactionCommand(data []byte) error {
	payload, err := util.GobDecode[transactionPayload](data)
	if err != nil {
		return err
	}

	transaction, err := util.GobDecode[blockchain.Transaction](payload.Transaction)
	if err != nil {
		return err
	}

	fmt.Printf("Received transaction %s\n", hex.EncodeToString(transaction.ID))

	if node.ledger.Blockchain.VerifyTransaction(transaction) == false {
		return fmt.Errorf("Invalid transaction %s", hex.EncodeToString(transaction.ID))
	}

	node.transactionTransitWorker.Confirm(transaction.ID)

	if node.ledger.MemoryPool.Contains(transaction.ID) == false {
		node.ledger.MemoryPool.Add(transaction)
		node.BroadcastTransaction(transaction, []string{payload.AddrFrom})
	}

	return nil
}
