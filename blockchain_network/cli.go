package blockchain_network

import (
	"flag"
	"fmt"
	"log"

	"example.com/blockchainApp/blockchain"
)

type CLI struct {
	client *blockchain.Client
	node   *Node
}

func NewCLI(node *Node) *CLI {
	return &CLI{
		client: blockchain.NewClient(node.nodeID, node.blockchain),
		node:   node,
	}
}

func NewStandaloneCLI(nodeID string, bc *blockchain.Blockchain) *CLI {
	return &CLI{client: blockchain.NewClient(nodeID, bc)}
}

func (cli *CLI) printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  createblockchain -address ADDRESS - Create a blockchain and send genesis block reward to ADDRESS")
	fmt.Println("  createwallet - Generates a new key-pair and saves it into the wallet file")
	fmt.Println("  getbalance -address ADDRESS - Get balance of ADDRESS")
	fmt.Println("  getallbalances - Get balances of all addresses")
	fmt.Println("  listaddresses - Lists all addresses from the wallet file")
	fmt.Println("  printchain - Print all the blocks of the blockchain")
	fmt.Println("  reindexutxo - Rebuild the UTXO set")
	fmt.Println("  send -from FROM -to TO -amount AMOUNT -mine - Send AMOUNT of coins from FROM address to TO. Mine on the same node, when -mine is set.")
}

func (cli *CLI) validateArgs(args []string) bool {
	if len(args) < 1 {
		cli.printUsage()
		return false
	}
	return true
}

func (cli *CLI) Dispatch(args []string) {
	if cli.validateArgs(args) == false {
		return
	}

	getBalanceCmd := flag.NewFlagSet("getbalance", flag.ContinueOnError)
	getAllBalancesCmd := flag.NewFlagSet("getallbalances", flag.ContinueOnError)
	createBlockchainCmd := flag.NewFlagSet("createblockchain", flag.ContinueOnError)
	createWalletCmd := flag.NewFlagSet("createwallet", flag.ContinueOnError)
	listAddressesCmd := flag.NewFlagSet("listaddresses", flag.ContinueOnError)
	printChainCmd := flag.NewFlagSet("printchain", flag.ContinueOnError)
	reindexUTXOCmd := flag.NewFlagSet("reindexutxo", flag.ContinueOnError)
	sendCmd := flag.NewFlagSet("send", flag.ContinueOnError)

	getBalanceAddress := getBalanceCmd.String("address", "", "The address to get balance for")
	createBlockchainAddress := createBlockchainCmd.String("address", "", "The address to send genesis block reward to")
	sendFrom := sendCmd.String("from", "", "Source wallet address")
	sendTo := sendCmd.String("to", "", "Destination wallet address")
	sendAmount := sendCmd.Int("amount", 0, "Amount to send")
	sendMine := sendCmd.Bool("mine", false, "Mine immediately on the same node")

	switch args[0] {
	case "getbalance":
		if err := getBalanceCmd.Parse(args[1:]); err != nil {
			log.Printf("getbalance: %v", err)
			return
		}
	case "getallbalances":
		if err := getAllBalancesCmd.Parse(args[1:]); err != nil {
			log.Printf("getallbalances: %v", err)
			return
		}
	case "createblockchain":
		if err := createBlockchainCmd.Parse(args[1:]); err != nil {
			log.Printf("createblockchain: %v", err)
			return
		}
	case "createwallet":
		if err := createWalletCmd.Parse(args[1:]); err != nil {
			log.Printf("createwallet: %v", err)
			return
		}
	case "listaddresses":
		if err := listAddressesCmd.Parse(args[1:]); err != nil {
			log.Printf("listaddresses: %v", err)
			return
		}
	case "printchain":
		if err := printChainCmd.Parse(args[1:]); err != nil {
			log.Printf("printchain: %v", err)
			return
		}
	case "reindexutxo":
		if err := reindexUTXOCmd.Parse(args[1:]); err != nil {
			log.Printf("reindexutxo: %v", err)
			return
		}
	case "send":
		if err := sendCmd.Parse(args[1:]); err != nil {
			log.Printf("send: %v", err)
			return
		}
	default:
		cli.printUsage()
	}

	if createBlockchainCmd.Parsed() {
		cli.createBlockchain(*createBlockchainAddress)
	}

	if getBalanceCmd.Parsed() {
		cli.getBalance(*getBalanceAddress)
	}

	if getAllBalancesCmd.Parsed() {
		cli.getAllBalances()
	}

	if createWalletCmd.Parsed() {
		cli.createWallet()
	}

	if listAddressesCmd.Parsed() {
		cli.listAddresses()
	}

	if printChainCmd.Parsed() {
		cli.printChain()
	}

	if reindexUTXOCmd.Parsed() {
		cli.reindexUTXO()
	}

	if sendCmd.Parsed() {
		cli.send(*sendFrom, *sendTo, *sendAmount, *sendMine)
	}
}

func (cli *CLI) createBlockchain(address string) {
	cli.client.CreateBlockchain(address)
	fmt.Println("Done!")
}

func (cli *CLI) getBalance(address string) {
	balance, err := cli.client.GetBalance(address)
	if err != nil {
		log.Printf("getbalance: %v", err)
		return
	}

	fmt.Printf("Balance of '%s': %d\n", address, balance)
}

func (cli *CLI) getAllBalances() {
	for _, addr := range cli.client.ListAddresses() {
		balance, err := cli.client.GetBalance(addr)
		if err != nil {
			fmt.Printf("Could not get balance of '%s': %v\n", addr, err)
			continue
		}

		fmt.Printf("Balance of '%s': %d\n", addr, balance)
	}
}

func (cli *CLI) createWallet() {
	fmt.Printf("Your new address: %s", cli.client.CreateWallet())
}

func (cli *CLI) listAddresses() {
	addresses := cli.client.ListAddresses()
	if len(addresses) == 0 {
		fmt.Println("No addresses found")
	}

	for _, address := range addresses {
		fmt.Printf("%s\n", address)
	}
}

func (cli *CLI) printChain() {
	for _, block := range cli.client.Blocks() {
		fmt.Printf("Prev. hash: %x\n", block.PrevBlockHash)
		fmt.Printf("Hash: %x\n", block.Hash)
		fmt.Printf("PoW: %t\n", blockchain.NewProofOfWork(block).Validate())

		for txIdx, tx := range block.Transactions {
			fmt.Printf("Transaction %d:\n", txIdx)
			fmt.Printf("  ID: %x\n", tx.ID)
			for inIdx, in := range tx.Vin {
				fmt.Printf("  Input %d: TxID %x, Vout %d, PubKey %x\n", inIdx, in.TxID, in.Vout, in.PubKey)
			}
			for outIdx, out := range tx.Vout {
				fmt.Printf("  Output %d: Value %d, PubKeyHash %x\n", outIdx, out.Value, out.PubKeyHash)
			}
		}
		fmt.Println()
	}
}

func (cli *CLI) reindexUTXO() {
	cli.client.ReindexUTXO()
}

func (cli *CLI) send(from string, to string, amount int, mineInstantly bool) {
	if mineInstantly {
		if err := cli.client.Send(from, to, amount); err != nil {
			log.Printf("send: %v", err)
		}
		return
	}

	if cli.node == nil {
		log.Print("send without -mine requires a running node")
		return
	}

	tx, err := blockchain.CreateUTXOTransaction(cli.node.blockchain, cli.node.nodeID, from, to, amount)
	if err != nil {
		log.Printf("send: %v", err)
		return
	}
	cli.node.SendTransactionCommand(cli.node.knownNodes[0], tx)
}
