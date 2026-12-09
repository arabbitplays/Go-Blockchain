package main

import (
	"flag"
	"fmt"
	"log"

	"example.com/blockchainApp/blockchain"
	"example.com/blockchainApp/client"
	"example.com/blockchainApp/node"
)

const dataDir = "./data"

const (
	nodeFull  = node.NodeTypeFull
	nodeMiner = node.NodeTypeMiner

	apiCLI  = "cli"
	apiREST = "rest"
)

type CLI struct{}

func NewCLI() *CLI {
	return &CLI{}
}

func (cli *CLI) printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  -nodeID ID               Node ID and P2P port (default: oschdi)")
	fmt.Println("  -node [full | miner]     Node type (default: full)")
	fmt.Println("  -api  [cli | rest]       Interface to expose (default: cli)")
	fmt.Println("  -restPort PORT           REST API port when -api rest is set (default: 8080)")
	fmt.Println("  -seedNode ADDRESS        Initial peer discovery address (default: localhost:3000)")
	fmt.Println("  -miningAddress ADDRESS   Required when -node miner is set")
}

func (cli *CLI) Dispatch(args []string) {
	flags := flag.NewFlagSet("blockchainApp", flag.ContinueOnError)
	nodeID := flags.String("nodeID", "oschdi", "Node ID and P2P port")
	nodeType := flags.String("node", nodeFull, "Node type: full or miner")
	api := flags.String("api", apiCLI, "Interface: cli or rest")
	restPort := flags.Int("restPort", 8080, "REST API port")
	seedNode := flags.String("seedNode", node.DefaultPrimaryNode, "Initial peer discovery address")
	miningAddress := flags.String("miningAddress", "", "Address that receives mining rewards (required for -node miner)")

	if err := flags.Parse(args); err != nil {
		cli.printUsage()
		return
	}

	if *nodeID == "" {
		fmt.Println("-nodeID must not be empty")
		cli.printUsage()
		return
	}

	if *nodeType != nodeFull && *nodeType != nodeMiner {
		fmt.Printf("invalid -node %q: expected %q or %q\n", *nodeType, nodeFull, nodeMiner)
		cli.printUsage()
		return
	}

	if *api != apiCLI && *api != apiREST {
		fmt.Printf("invalid -api %q: expected %q or %q\n", *api, apiCLI, apiREST)
		cli.printUsage()
		return
	}

	if *restPort < 1 || *restPort > 65535 {
		fmt.Printf("invalid -restPort %d: expected a port between 1 and 65535\n", *restPort)
		cli.printUsage()
		return
	}

	if *nodeType == nodeMiner && *miningAddress == "" {
		fmt.Println("-miningAddress is required when -node miner is set")
		cli.printUsage()
		return
	}

	cli.run(*nodeType, *api, *miningAddress, *nodeID, *restPort, *seedNode)
}

func (cli *CLI) run(nodeType, api, miningAddress, nodeID string, restPort int, seedNode string) {
	var (
		n   *node.Node
		err error
	)
	switch nodeType {
	case nodeFull:
		n, err = node.NewNodeWithPrimary(dataDir, nodeID, "", seedNode)
	case nodeMiner:
		n, err = node.NewNodeWithPrimary(dataDir, nodeID, blockchain.BlockchainAddress(miningAddress), seedNode)
	}
	if err != nil {
		log.Fatalf("failed to initialize node: %v", err)
	}

	go n.Run()

	services, err := client.NewServices(dataDir, nodeID, n)
	if err != nil {
		log.Fatalf("failed to initialize services: %v", err)
	}

	switch api {
	case apiCLI:
		console := client.NewCLI(services)
		console.Run()
	case apiREST:
		server := client.NewRESTServer(services, fmt.Sprintf(":%d", restPort))
		log.Fatal(server.Run())
	}
}
