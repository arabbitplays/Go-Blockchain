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
	nodeFull  = blockchain_network.NodeTypeFull
	nodeMiner = blockchain_network.NodeTypeMiner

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
	node := flags.String("node", nodeFull, "Node type: full or miner")
	api := flags.String("api", apiCLI, "Interface: cli or rest")
	restPort := flags.Int("restPort", 8080, "REST API port")
	seedNode := flags.String("seedNode", blockchain_network.DefaultPrimaryNode, "Initial peer discovery address")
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

	if *restPort < 1 || *restPort > 65535 {
		fmt.Printf("invalid -restPort %d: expected a port between 1 and 65535\n", *restPort)
		cli.printUsage()
		return
	}

	if *node == nodeMiner && *miningAddress == "" {
		fmt.Println("-miningAddress is required when -node miner is set")
		cli.printUsage()
		return
	}

	cli.run(*node, *api, *miningAddress, *nodeID, *restPort, *seedNode)
}

func (cli *CLI) run(nodeType, api, miningAddress, nodeID string, restPort int, seedNode string) {
	var node *blockchain_network.Node
	if nodeType == nodeFull {
		node = blockchain_network.NewNodeWithPrimary(dataDir, nodeID, "", seedNode)
	} else if nodeType == nodeMiner {
		node = blockchain_network.NewNodeWithPrimary(dataDir, nodeID, miningAddress, seedNode)
	}

	go node.Run()

	services := blockchain_client.NewServices(dataDir, nodeID, node)
	if api == apiCLI {
		cli := blockchain_client.NewCLI(services)
		cli.Run()
	} else if api == apiREST {
		server := blockchain_client.NewRESTServer(services, fmt.Sprintf(":%d", restPort))
		log.Fatal(server.Run())
	}
}
