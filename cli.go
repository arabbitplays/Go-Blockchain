package main

import (
	"flag"
	"fmt"

	"example.com/blockchainApp/blockchain_client"
)

const dataDir = "./data"

type CLI struct {
	nodeID string
}

func NewCLI(nodeID string) *CLI {
	return &CLI{nodeID: nodeID}
}

func (cli *CLI) printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  cli                     Start a node and open an interactive console")
	fmt.Println("  miner -address ADDRESS  Start a mining node that rewards ADDRESS")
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

	minerCmd := flag.NewFlagSet("miner", flag.ExitOnError)
	minerAddress := minerCmd.String("address", "", "The address that receives mining rewards")

	switch args[0] {
	case "cli":
		cli.cliNode(cli.nodeID)
	case "miner":
		minerCmd.Parse(args[1:])
		if *minerAddress == "" {
			fmt.Println("miner: -address ADDRESS is required")
			cli.printUsage()
			return
		}
		cli.miningNode(cli.nodeID, *minerAddress)
	default:
		cli.printUsage()
	}
}

func (cli *CLI) cliNode(nodeID string) {
	service := blockchain_client.NewBlockchainService(dataDir, nodeID, "")
	node := blockchain_client.NewCLINode(service)
	node.Run()
}

func (cli *CLI) miningNode(nodeID string, miningAddress string) {
	service := blockchain_client.NewBlockchainService(dataDir, nodeID, miningAddress)
	node := blockchain_client.NewMinerNode(service)
	node.Run()
}
