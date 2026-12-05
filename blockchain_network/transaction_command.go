package blockchain_network

import (
	"bytes"
	"encoding/gob"
	"encoding/hex"
	"fmt"

	"example.com/blockchainApp/blockchain"
	"example.com/blockchainApp/network"
)

const transactionCmd = "tx"

type transactionPayload struct {
	Transaction []byte
	AddrFrom    string
}

func (node *Node) SendTransactionCommand(receiver string, transaction *blockchain.Transaction) {
	serializedTransaction, err := transaction.Serialize()
	if err != nil {
		fmt.Printf("Failed to send transaction %s\n", hex.EncodeToString(transaction.ID))
		return
	}

	payload := transactionPayload{serializedTransaction, node.server.Address}
	request := network.Request{Command: transactionCmd, Data: payload}
	node.server.SendCommand(receiver, &request)
}

func (node *Node) HandleTransactionCommand(data []byte) error {
	var buffer bytes.Buffer
	var payload transactionPayload

	buffer.Write(data)
	dec := gob.NewDecoder(&buffer)
	err := dec.Decode(&payload)
	if err != nil {
		return err
	}

	transaction, err := blockchain.DeserializeTransaction(payload.Transaction)
	if err != nil {
		return err
	}

	fmt.Printf("Received transaction %s\n", hex.EncodeToString(transaction.ID))
	node.memPool.Add(transaction)

	if node.server.Address == node.knownNodes[0] {
		for _, address := range node.knownNodes {
			if address != node.server.Address && address != payload.AddrFrom {
				node.SendInventoryCommand(address, itemTypeTransaction, [][]byte{transaction.ID})
			}
		}
	} else {
		if len(node.miningAddress) > 0 && node.memPool.HasEnoughForBlock() {
			block, err := node.mineTransactionsInMemPool()
			if err != nil {
				return err
			}

			if block != nil {
				node.broadcastBlock(block)
			}
		}
	}

	if len(node.transactionsInTransit) > 0 {
		node.RequestNextTransactionInTransit(payload.AddrFrom)
	}

	return nil
}

func (node *Node) mineTransactionsInMemPool() (*blockchain.Block, error) {
	transactions := node.memPool.GetValidTransactionsForBlock(node.blockchain)
	if len(transactions) == 0 {
		fmt.Println("No valid transactions found, waiting for more")
		return nil, nil
	}

	cbtx := blockchain.NewCoinbaseTX(node.miningAddress, "")
	transactions = append(transactions, cbtx)
	newBlock, err := node.blockchain.MineBlock(transactions)
	if err != nil {
		return nil, err
	}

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

func (node *Node) broadcastBlock(block *blockchain.Block) {
	for _, address := range node.knownNodes {
		if address != node.server.Address {
			node.SendInventoryCommand(address, itemTypeBlock, [][]byte{block.Hash})
		}
	}
}
