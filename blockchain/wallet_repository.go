package blockchain

import (
	"crypto/elliptic"
	"encoding/gob"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"example.com/blockchainApp/util"
)

type WalletRepo struct {
	dataDir string
	nodeID  string
	Wallets map[string]*Wallet
}

const walletFile = "wallet_%s.dat"

func walletFilePath(dataDir, nodeID string) string {
	return filepath.Join(dataDir, fmt.Sprintf(walletFile, nodeID))
}

func NewWalletRepo(dataDir, nodeID string) *WalletRepo {
	repo := WalletRepo{dataDir: dataDir, nodeID: nodeID, Wallets: make(map[string]*Wallet)}
	repo.loadFromFile()
	return &repo
}

func (repo *WalletRepo) GetAddresses() []string {
	var addresses []string
	for address := range repo.Wallets {
		addresses = append(addresses, address)
	}
	return addresses
}

func (repo *WalletRepo) CreateNewWallet() *Wallet {
	wallet := NewWallet()
	address := fmt.Sprintf("%s", wallet.GetAddress())

	repo.Wallets[address] = wallet
	repo.saveToFile()

	return wallet
}

func (repo *WalletRepo) GetWallet(address string) (*Wallet, bool) {
	if repo.Wallets[address] == nil {
		return nil, false
	}
	return repo.Wallets[address], true
}

func (repo *WalletRepo) loadFromFile() error {
	walletFile := walletFilePath(repo.dataDir, repo.nodeID)
	if _, err := os.Stat(walletFile); os.IsNotExist(err) {
		return err
	}

	fileContent, err := os.ReadFile(walletFile)
	if err != nil {
		log.Panic(err)
	}

	gob.Register(elliptic.P256())
	loadedRepo, err := util.GobDecode[WalletRepo](fileContent)
	if err != nil {
		log.Panic(err)
	}

	repo.Wallets = loadedRepo.Wallets

	return nil
}

func (repo *WalletRepo) saveToFile() {
	gob.Register(elliptic.P256())
	content, err := util.GobEncode(repo)
	if err != nil {
		log.Panic(err)
	}

	walletFile := walletFilePath(repo.dataDir, repo.nodeID)
	if err := os.WriteFile(walletFile, content, 0644); err != nil {
		log.Panic(err)
	}
}

func (repo *WalletRepo) Destroy() {
	walletFile := walletFilePath(repo.dataDir, repo.nodeID)
	os.Remove(walletFile)
}
