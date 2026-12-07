package main

import "os"

func main() {
	NewCLI().Dispatch(os.Args[1:])
}
