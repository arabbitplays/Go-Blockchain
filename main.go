package main

import "os"

func main() {
	nodeID := os.Getenv("NODE_ID")
	if nodeID == "" {
		nodeID = "oschdi"
	}

	NewCLI(nodeID).Dispatch(os.Args[1:])
}
