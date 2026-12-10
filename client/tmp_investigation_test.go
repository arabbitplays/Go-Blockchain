package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/blockchainApp/blockchain"
	"example.com/blockchainApp/node"
)

func TestInvestigateSendEndpoint(t *testing.T) {
	dir := t.TempDir()

	repo, err := blockchain.NewWalletRepository(dir, "node1")
	if err != nil {
		t.Fatal(err)
	}
	fromWallet, err := repo.CreateNewWallet()
	if err != nil {
		t.Fatal(err)
	}
	toWallet, err := repo.CreateNewWallet()
	if err != nil {
		t.Fatal(err)
	}

	opt := blockchain.NewDefaultOptions()
	opt.GenesisAddress = fromWallet.GetAddress()
	bc, err := blockchain.Create(dir, "node1", opt)
	if err != nil {
		t.Fatal(err)
	}
	if err := bc.Close(); err != nil {
		t.Fatal(err)
	}

	n, err := node.NewNodeWithPrimary(dir, "node1", "", "localhost:1")
	if err != nil {
		t.Fatal(err)
	}
	defer n.Close()

	services, err := NewServices(dir, "node1", n)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(NewRESTServer(services, "").Handler())
	defer server.Close()

	body, _ := json.Marshal(map[string]any{
		"from":   fromWallet.GetAddress(),
		"to":     toWallet.GetAddress(),
		"amount": 1,
	})
	resp, err := http.Post(server.URL+"/transactions", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	fmt.Printf("status=%d body=%s\n", resp.StatusCode, out)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.StatusCode, out)
	}
}
