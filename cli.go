package main

import (
	"flag"
	"fmt"
	"log"

	"example.com/blockchainApp/blockchain_client"
	"example.com/blockchainApp/blockchain_network"
)

const dataDir = "./data"

const (
	nodeFull  = "full"
	nodeMiner = "miner"

	apiCLI  = "cli"
	apiREST = "rest"
)

type CLI struct {
	nodeID string
}

func NewCLI(nodeID string) *CLI {
	return &CLI{nodeID: nodeID}
}

func (cli *CLI) printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  -node [full | miner]     Node type (default: full)")
	fmt.Println("  -api  [cli | rest]       Interface to expose (default: cli)")
	fmt.Println("  -miningAddress ADDRESS   Required when -node miner is set")
}

func (cli *CLI) Dispatch(args []string) {
	flags := flag.NewFlagSet("blockchainApp", flag.ContinueOnError)
	node := flags.String("node", nodeFull, "Node type: full or miner")
	api := flags.String("api", apiCLI, "Interface: cli or rest")
	miningAddress := flags.String("miningAddress", "", "Address that receives mining rewards (required for -node miner)")

	if err := flags.Parse(args); err != nil {
		cli.printUsage()
		return
	}

	if *node != nodeFull && *node != nodeMiner {
		fmt.Printf("invalid -node %q: expected %q or %q\n", *node, nodeFull, nodeMiner)
		cli.printUsage()
		return
	}

	if *api != apiCLI && *api != apiREST {
		fmt.Printf("invalid -api %q: expected %q or %q\n", *api, apiCLI, apiREST)
		cli.printUsage()
		return
	}

	if *node == nodeMiner && *miningAddress == "" {
		fmt.Println("-miningAddress is required when -node miner is set")
		cli.printUsage()
		return
	}

	cli.run(*node, *api, *miningAddress)
}

func (cli *CLI) run(nodeType, api, miningAddress string) {
	var node *blockchain_network.Node
	if nodeType == nodeFull {
		node = blockchain_network.NewNode(dataDir, cli.nodeID, "")
	} else if nodeType == nodeMiner {
		node = blockchain_network.NewNode(dataDir, cli.nodeID, miningAddress)
	}

	go node.Run()

	service := blockchain_client.NewBlockchainService(dataDir, cli.nodeID, node)
	if api == apiCLI {
		cli := blockchain_client.NewCLI(service)
		cli.Run()
	} else if api == apiREST {
		server := blockchain_client.NewRESTServer(service, ":8080")
		log.Fatal(server.Run())
	}
}
