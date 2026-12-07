package blockchain_client

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

type CLI struct {
	service *BlockchainService
}

func NewCLI(service *BlockchainService) *CLI {
	return &CLI{service: service}
}

func (cli *CLI) printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  createwallet - Generates a new key-pair and saves it into the wallet file")
	fmt.Println("  getbalance -address ADDRESS - Get balance of ADDRESS")
	fmt.Println("  getallbalances - Get balances of all addresses")
	fmt.Println("  listaddresses - Lists all addresses from the wallet file")
	fmt.Println("  listnodes - Lists all known nodes")
	fmt.Println("  printchain - Print all the blocks of the blockchain")
	fmt.Println("  reindexutxo - Rebuild the UTXO set")
	fmt.Println("  send -from FROM -to TO -amount AMOUNT -mine - Send AMOUNT of coins from FROM address to TO. Mine on the same node, when -mine is set.")
	fmt.Println("  alias -name NAME -address ADDRESS - Store NAME as the alias for ADDRESS")
}

func (cli *CLI) validateArgs(args []string) bool {
	if len(args) < 1 {
		cli.printUsage()
		return false
	}
	return true
}

func (cli *CLI) Run() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		args := strings.Fields(scanner.Text())
		if len(args) == 0 {
			continue
		}

		cli.Dispatch(args)
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Reading console input failed: %v", err)
	}
}

func (cli *CLI) Dispatch(args []string) {
	if cli.validateArgs(args) == false {
		return
	}

	getBalanceCmd := flag.NewFlagSet("getbalance", flag.ContinueOnError)
	getAllBalancesCmd := flag.NewFlagSet("getallbalances", flag.ContinueOnError)
	createWalletCmd := flag.NewFlagSet("createwallet", flag.ContinueOnError)
	listAddressesCmd := flag.NewFlagSet("listaddresses", flag.ContinueOnError)
	listNodesCmd := flag.NewFlagSet("listnodes", flag.ContinueOnError)
	printChainCmd := flag.NewFlagSet("printchain", flag.ContinueOnError)
	reindexUTXOCmd := flag.NewFlagSet("reindexutxo", flag.ContinueOnError)
	sendCmd := flag.NewFlagSet("send", flag.ContinueOnError)
	aliasCmd := flag.NewFlagSet("alias", flag.ContinueOnError)

	getBalanceAddress := getBalanceCmd.String("address", "", "The address to get balance for")
	sendFrom := sendCmd.String("from", "", "Source wallet address")
	sendTo := sendCmd.String("to", "", "Destination wallet address")
	sendAmount := sendCmd.Int("amount", 0, "Amount to send")
	sendMine := sendCmd.Bool("mine", false, "Mine immediately on the same node")
	aliasName := aliasCmd.String("name", "", "Alias for the address")
	aliasTo := aliasCmd.String("address", "", "Address to store under the alias")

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
	case "listnodes":
		if err := listNodesCmd.Parse(args[1:]); err != nil {
			log.Printf("listnodes: %v", err)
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
	case "alias":
		if err := aliasCmd.Parse(args[1:]); err != nil {
			log.Printf("alias: %v", err)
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

	if listNodesCmd.Parsed() {
		cli.listNodes()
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

	if aliasCmd.Parsed() {
		cli.addAlias(*aliasName, *aliasTo)
	}
}

func (cli *CLI) getBalance(address string) {
	balance, err := cli.service.Balance(address)
	if err != nil {
		log.Printf("getbalance: %v", err)
		return
	}

	fmt.Printf("Balance of '%s': %d\n", address, balance)
}

func (cli *CLI) getAllBalances() {
	for _, address := range cli.service.Addresses() {
		balance, err := cli.service.Balance(address)
		if err != nil {
			fmt.Printf("Could not get balance of '%s': %v\n", address, err)
			continue
		}

		fmt.Printf("Balance of '%s': %d\n", address, balance)
	}
}

func (cli *CLI) createWallet() {
	fmt.Printf("Your new address: %s", cli.service.CreateWallet())
}

func (cli *CLI) addAlias(name string, address string) {
	if err := cli.service.AddAlias(name, address); err != nil {
		log.Printf("alias: %v", err)
		return
	}

	fmt.Printf("Stored alias '%s' for address %s\n", name, address)
}

func (cli *CLI) listAddresses() {
	addresses := cli.service.Addresses()
	if len(addresses) == 0 {
		fmt.Println("No addresses found")
	}

	for _, address := range addresses {
		fmt.Printf("%s\n", address)
	}
}

func (cli *CLI) listNodes() {
	nodes := cli.service.ListNodes()
	if len(nodes) == 0 {
		fmt.Println("No nodes found")
	}

	for _, node := range nodes {
		fmt.Printf("%s\n", node)
	}
}

func (cli *CLI) printChain() {
	for _, chainBlock := range cli.service.Blocks() {
		block := chainBlock.Block

		fmt.Printf("Prev. hash: %x\n", block.PrevBlockHash)
		fmt.Printf("Hash: %x\n", block.Hash)
		fmt.Printf("PoW: %t\n", chainBlock.ProofOfWorkValid)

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
	if err := cli.service.ReindexUTXO(); err != nil {
		log.Printf("reindexutxo: %v", err)
	}
}

func (cli *CLI) send(from string, to string, amount int, mineInstantly bool) {
	if err := cli.service.Send(from, to, amount, mineInstantly); err != nil {
		log.Printf("send: %v", err)
	}
}
