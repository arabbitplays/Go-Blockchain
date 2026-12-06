package blockchain_client

import (
	"fmt"
	"strings"
	"testing"

	"example.com/blockchainApp/blockchain"
)

const testNodeID = "test"

type testSetup struct {
	service      *BlockchainService
	cli          *CLI
	creationAddr string
}

func setup(t *testing.T) testSetup {
	t.Helper()

	dataDir := t.TempDir()

	service := &BlockchainService{
		dataDir:     dataDir,
		nodeID:      testNodeID,
		addressBook: NewAddressBook(dataDir, testNodeID),
	}
	addr := service.CreateWallet()

	options := blockchain.NewOptions()
	options.GenesisAddress = addr
	options.POWDifficulty = 5

	bc, err := blockchain.Create(dataDir, testNodeID, options)
	if err != nil {
		t.Fatalf("create blockchain: %v", err)
	}
	service.blockchain = bc
	service.utxoSet = blockchain.NewUTXOSet(bc)

	t.Cleanup(func() {
		bc.Close()
		blockchain.Destroy(dataDir, testNodeID)
	})

	return testSetup{service: service, cli: NewCLI(service), creationAddr: addr}
}

func TestListAddresses(t *testing.T) {
	setup := setup(t)

	actual := setup.service.Addresses()
	expected := []string{setup.creationAddr}
	if compareAddresses(actual, expected) == false {
		t.Errorf("List addresses failed: %s", getAddressErrorMessage(actual, expected))
	}

	newAddr := setup.service.CreateWallet()
	actual = setup.service.Addresses()
	expected = []string{setup.creationAddr, newAddr}
	if compareAddresses(actual, expected) == false {
		t.Errorf("List addresses failed: %s", getAddressErrorMessage(actual, expected))
	}
}

func compareAddresses(actual []string, expected []string) bool {
	if len(actual) != len(expected) {
		return false
	}

	counts := make(map[string]int, len(expected))
	for _, addr := range expected {
		counts[addr]++
	}

	for _, addr := range actual {
		counts[addr]--
		if counts[addr] < 0 {
			return false
		}
	}

	return true
}

func getAddressErrorMessage(actual []string, expected []string) string {
	var b strings.Builder

	b.WriteString("Actual:\n")
	for _, a := range actual {
		fmt.Fprintf(&b, "  - %s\n", a)
	}

	b.WriteString("Expected:\n")
	for _, e := range expected {
		fmt.Fprintf(&b, "  - %s\n", e)
	}

	return b.String()
}

func TestSendSuccess(t *testing.T) {
	setup := setup(t)

	addr := setup.service.CreateWallet()
	assertBalance(t, setup.service, setup.creationAddr, 10)
	assertBalance(t, setup.service, addr, 0)

	if err := setup.service.Send(setup.creationAddr, addr, 6, true); err != nil {
		t.Fatalf("Send failed: %v", err)
	}
	assertBalance(t, setup.service, setup.creationAddr, 10-6+10) // 14
	assertBalance(t, setup.service, addr, 6)

	secondAddr := setup.service.CreateWallet()
	if err := setup.service.Send(addr, setup.creationAddr, 5, true); err != nil {
		t.Fatalf("Send failed: %v", err)
	}
	if err := setup.service.Send(setup.creationAddr, secondAddr, 13, true); err != nil {
		t.Fatalf("Send failed: %v", err)
	}
	assertBalance(t, setup.service, setup.creationAddr, 14+5-13+10) // 16
	assertBalance(t, setup.service, addr, 6-5+10)                   // 11
	assertBalance(t, setup.service, secondAddr, 13)
}

func TestSendFailed(t *testing.T) {
	setup := setup(t)

	addr := setup.service.CreateWallet()
	if err := setup.service.Send(setup.creationAddr, addr, 11, true); err == nil {
		t.Fatal("Send succeeded, expected insufficient balance error")
	}
	assertBalance(t, setup.service, setup.creationAddr, 10)
	assertBalance(t, setup.service, addr, 0)
}

func assertBalance(t *testing.T, service *BlockchainService, address string, expected int) {
	t.Helper()

	actual, err := service.Balance(address)
	if err != nil {
		t.Fatalf("GetBalance(%q) failed: %v", address, err)
	}
	if actual != expected {
		t.Errorf("Wrong balance on '%s': Expected %d, Got %d", address, expected, actual)
	}
}
