package blockchain_network

import (
	"bufio"
	"log"
	"os"
	"strings"
)

type CLINode struct {
	node *Node
	cli  *CLI
}

func NewCLINode(dataDir string, nodeID string) *CLINode {
	node := NewNode(dataDir, nodeID, "")
	return &CLINode{
		node: node,
		cli:  NewCLI(dataDir, node),
	}
}

func (node *CLINode) Run() {
	go node.node.Run()

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		args := strings.Fields(scanner.Text())
		if len(args) == 0 {
			continue
		}

		node.cli.Dispatch(args)
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Reading console input failed: %v", err)
	}
}
