package blockchain_client

import (
	"bufio"
	"log"
	"os"
	"strings"
)

type CLINode struct {
	service *BlockchainService
	cli     *CLI
}

func NewCLINode(service *BlockchainService) *CLINode {
	return &CLINode{
		service: service,
		cli:     NewCLI(service),
	}
}

func (node *CLINode) Run() {
	go node.service.Run()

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
