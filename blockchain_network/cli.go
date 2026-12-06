package blockchain_network

import (
	"flag"
	"fmt"
	"log"

	"example.com/blockchainApp/blockchain"
)

type CLI struct {
	dataDir    string
	nodeID     string
	blockchain *blockchain.Blockchain
	utxoSet    *blockchain.UTXOSet
	node       *Node
}

func NewCLI(dataDir string, node *Node) *CLI {
	return &CLI{
		dataDir:    dataDir,
		nodeID:     node.nodeID,
		blockchain: node.blockchain,
		utxoSet:    blockchain.NewUTXOSet(node.blockchain),
		node:       node,
	}
}

func (cli *CLI) printUsage() {
	fmt.Println("Usage:")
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
	createWalletCmd := flag.NewFlagSet("createwallet", flag.ContinueOnError)
	listAddressesCmd := flag.NewFlagSet("listaddresses", flag.ContinueOnError)
	printChainCmd := flag.NewFlagSet("printchain", flag.ContinueOnError)
	reindexUTXOCmd := flag.NewFlagSet("reindexutxo", flag.ContinueOnError)
	sendCmd := flag.NewFlagSet("send", flag.ContinueOnError)

	getBalanceAddress := getBalanceCmd.String("address", "", "The address to get balance for")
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

func (cli *CLI) getBalance(address string) {
	balance, err := cli.balance(address)
	if err != nil {
		log.Printf("getbalance: %v", err)
		return
	}

	fmt.Printf("Balance of '%s': %d\n", address, balance)
}

func (cli *CLI) balance(address string) (int, error) {
	if !blockchain.ValidateAddress(address) {
		return 0, fmt.Errorf("ERROR: Address is not valid")
	}

	publicKeyHash := blockchain.GetPubKeyHashFromAddress([]byte(address))
	unspentOutputs, err := cli.utxoSet.FindUnspentOutputs(publicKeyHash)
	if err != nil {
		return 0, err
	}

	balance := 0
	for _, out := range unspentOutputs {
		balance += out.Value
	}

	return balance, nil
}

func (cli *CLI) getAllBalances() {
	for _, addr := range cli.addresses() {
		balance, err := cli.balance(addr)
		if err != nil {
			fmt.Printf("Could not get balance of '%s': %v\n", addr, err)
			continue
		}

		fmt.Printf("Balance of '%s': %d\n", addr, balance)
	}
}

func (cli *CLI) createWallet() {
	fmt.Printf("Your new address: %s", cli.newWallet())
}

func (cli *CLI) newWallet() string {
	walletRepo := blockchain.NewWalletRepo(cli.dataDir, cli.nodeID)
	wallet := walletRepo.CreateNewWallet()

	return string(wallet.GetAddress())
}

func (cli *CLI) listAddresses() {
	addresses := cli.addresses()
	if len(addresses) == 0 {
		fmt.Println("No addresses found")
	}

	for _, address := range addresses {
		fmt.Printf("%s\n", address)
	}
}

func (cli *CLI) addresses() []string {
	walletRepo := blockchain.NewWalletRepo(cli.dataDir, cli.nodeID)
	return walletRepo.GetAddresses()
}

func (cli *CLI) printChain() {
	iter := cli.blockchain.Iterator()

	for {
		block := iter.Next()

		fmt.Printf("Prev. hash: %x\n", block.PrevBlockHash)
		fmt.Printf("Hash: %x\n", block.Hash)
		fmt.Printf("PoW: %t\n", cli.blockchain.VerifyProofOfWork(block))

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

		if len(block.PrevBlockHash) == 0 {
			break
		}
	}
}

func (cli *CLI) reindexUTXO() {
	if err := cli.utxoSet.Reindex(); err != nil {
		log.Printf("reindexutxo: %v", err)
	}
}

func (cli *CLI) send(from string, to string, amount int, mineInstantly bool) {
	if !mineInstantly && cli.node == nil {
		log.Print("send without -mine requires a running node")
		return
	}

	walletRepo := blockchain.NewWalletRepo(cli.dataDir, cli.nodeID)
	wallet := walletRepo.GetWallet(from)
	tx, err := blockchain.NewUTXOTransaction(&wallet, to, amount, cli.blockchain)
	if err != nil {
		log.Printf("send: %v", err)
		return
	}

	if mineInstantly {
		cbtx := cli.blockchain.NewCoinbaseTX(from, "")
		block, err := cli.blockchain.MineBlock([]*blockchain.Transaction{cbtx, tx})
		if err != nil {
			log.Printf("send: %v", err)
			return
		}

		// TODO bundle these into one transaction or add tip marker to utxo set
		if err := cli.blockchain.AddBlock(block); err != nil {
			log.Printf("send: %v", err)
			return
		}
		if err := cli.utxoSet.Update(block); err != nil {
			log.Printf("send: %v", err)
			return
		}
		return
	}

	cli.node.SendTransactionCommand(cli.node.knownNodes[0], tx)
}
