package blockchain_network

import (
	"fmt"
	"strings"
	"testing"

	"example.com/blockchainApp/blockchain"
)

const testNodeID = "test"

type testSetup struct {
	cli          *CLI
	creationAddr string
}

func setup(t *testing.T) testSetup {
	t.Helper()

	dataDir := t.TempDir()

	cli := &CLI{dataDir: dataDir, nodeID: testNodeID}
	addr := cli.newWallet()

	options := blockchain.NewOptions()
	options.GenesisAddress = addr
	options.POWDifficulty = 5

	bc, err := blockchain.Create(dataDir, testNodeID, options)
	if err != nil {
		t.Fatalf("create blockchain: %v", err)
	}
	cli.blockchain = bc
	cli.utxoSet = blockchain.NewUTXOSet(bc)

	t.Cleanup(func() {
		bc.Close()
		blockchain.Destroy(dataDir, testNodeID)
	})

	return testSetup{cli, addr}
}

// sendCoins mines a block containing a transfer and the coinbase reward. It
// mirrors the CLI's -mine path but returns errors so tests can assert them.
func sendCoins(cli *CLI, from string, to string, amount int) error {
	walletRepo := blockchain.NewWalletRepo(cli.dataDir, cli.nodeID)
	wallet := walletRepo.GetWallet(from)
	tx, err := blockchain.NewUTXOTransaction(&wallet, to, amount, cli.blockchain)
	if err != nil {
		return err
	}

	cbtx := cli.blockchain.NewCoinbaseTX(from, "")
	block, err := cli.blockchain.MineBlock([]*blockchain.Transaction{cbtx, tx})
	if err != nil {
		return err
	}

	if err := cli.blockchain.AddBlock(block); err != nil {
		return err
	}
	return cli.utxoSet.Update(block)
}

func TestListAddresses(t *testing.T) {
	setup := setup(t)

	actual := setup.cli.addresses()
	expected := []string{setup.creationAddr}
	if compareAddresses(actual, expected) == false {
		t.Errorf("List addresses failed: %s", getAddressErrorMessage(actual, expected))
	}

	newAddr := setup.cli.newWallet()
	actual = setup.cli.addresses()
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

	addr := setup.cli.newWallet()
	assertBalance(t, setup.cli, setup.creationAddr, 10)
	assertBalance(t, setup.cli, addr, 0)

	if err := sendCoins(setup.cli, setup.creationAddr, addr, 6); err != nil {
		t.Fatalf("Send failed: %v", err)
	}
	assertBalance(t, setup.cli, setup.creationAddr, 10-6+10) // 14
	assertBalance(t, setup.cli, addr, 6)

	secondAddr := setup.cli.newWallet()
	if err := sendCoins(setup.cli, addr, setup.creationAddr, 5); err != nil {
		t.Fatalf("Send failed: %v", err)
	}
	if err := sendCoins(setup.cli, setup.creationAddr, secondAddr, 13); err != nil {
		t.Fatalf("Send failed: %v", err)
	}
	assertBalance(t, setup.cli, setup.creationAddr, 14+5-13+10) // 16
	assertBalance(t, setup.cli, addr, 6-5+10)                   // 11
	assertBalance(t, setup.cli, secondAddr, 13)
}

func TestSendFailed(t *testing.T) {
	setup := setup(t)

	addr := setup.cli.newWallet()
	if err := sendCoins(setup.cli, setup.creationAddr, addr, 11); err == nil {
		t.Fatal("Send succeeded, expected insufficient balance error")
	}
	assertBalance(t, setup.cli, setup.creationAddr, 10)
	assertBalance(t, setup.cli, addr, 0)
}

func assertBalance(t *testing.T, cli *CLI, address string, expected int) {
	t.Helper()

	actual, err := cli.balance(address)
	if err != nil {
		t.Fatalf("GetBalance(%q) failed: %v", address, err)
	}
	if actual != expected {
		t.Errorf("Wrong balance on '%s': Expected %d, Got %d", address, expected, actual)
	}
}
