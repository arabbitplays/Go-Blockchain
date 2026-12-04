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

func NewCLINode(nodeID string) *CLINode {
	node := NewNode(nodeID, "")
	return &CLINode{
		node: node,
		cli:  NewCLI(node),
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
