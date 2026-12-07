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
	node.server.SendCommand(receiver, &request)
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

	if node.blockchain.VerifyTransaction(transaction) == false {
		return fmt.Errorf("Invalid transaction %s", hex.EncodeToString(transaction.ID))
	}

	if node.memPool.Contains(transaction.ID) == false {
		node.memPool.Add(transaction)
		node.BroadcastTransaction(transaction, []string{payload.AddrFrom})
	}

	if len(node.miningAddress) > 0 {
		block, err := node.mineTransactionsInMemPool()
		if err != nil {
			return err
		}

		if block != nil {
			node.BroadcastBlock(block, []string{})
		}
	}

	return nil
}

func (node *Node) mineTransactionsInMemPool() (*blockchain.Block, error) {
	transactions := node.memPool.GetValidTransactionsForBlock()
	if len(transactions) == 0 {
		fmt.Println("Not enough valid transactions found, waiting for more")
		return nil, nil
	}

	cbtx := node.blockchain.NewCoinbaseTX(node.miningAddress, "")
	transactions = append(transactions, cbtx)
	newBlock, err := node.blockchain.MineBlock(transactions)
	if err != nil {
		return nil, err
	}

	// TODO bundle these into one transaction or add tip marker to utxo set to achieve better error handling (also in the block command)
	if err := node.blockchain.AddBlock(newBlock); err != nil {
		return nil, err
	}
	utxo := blockchain.NewUTXOSet(node.blockchain)
	if err := utxo.Update(newBlock); err != nil {
		return nil, err
	}

	for _, tx := range transactions {
		node.memPool.Remove(tx.ID)
	}

	return newBlock, nil
}
