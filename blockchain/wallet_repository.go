package blockchain

import (
	"crypto/elliptic"
	"encoding/gob"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"example.com/blockchainApp/util"
)

type WalletRepository struct {
	dataDir string
	nodeID  string
	Wallets map[BlockchainAddress]*Wallet
}

const walletFile = "wallet_%s.dat"

func walletFilePath(dataDir, nodeID string) string {
	return filepath.Join(dataDir, fmt.Sprintf(walletFile, nodeID))
}

func NewWalletRepository(dataDir, nodeID string) (*WalletRepository, error) {
	repo := &WalletRepository{dataDir: dataDir, nodeID: nodeID, Wallets: make(map[BlockchainAddress]*Wallet)}
	if err := repo.loadFromFile(); err != nil {
		return nil, fmt.Errorf("load wallets: %w", err)
	}
	return repo, nil
}

func (repo *WalletRepository) GetAddresses() []BlockchainAddress {
	addresses := make([]BlockchainAddress, 0, len(repo.Wallets))
	for address := range repo.Wallets {
		addresses = append(addresses, address)
	}
	return addresses
}

func (repo *WalletRepository) CreateNewWallet() (*Wallet, error) {
	wallet, err := NewWallet()
	if err != nil {
		return nil, err
	}
	address := wallet.GetAddress()

	repo.Wallets[address] = wallet
	if err := repo.saveToFile(); err != nil {
		return nil, fmt.Errorf("save wallets: %w", err)
	}

	return wallet, nil
}

func (repo *WalletRepository) GetWallet(address BlockchainAddress) (*Wallet, bool) {
	wallet := repo.Wallets[address]
	if wallet == nil {
		return nil, false
	}
	return wallet, true
}

func (repo *WalletRepository) loadFromFile() error {
	walletFile := walletFilePath(repo.dataDir, repo.nodeID)
	fileContent, err := os.ReadFile(walletFile)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}

	gob.Register(elliptic.P256())
	loadedRepo, err := util.GobDecode[WalletRepository](fileContent)
	if err != nil {
		return err
	}

	if loadedRepo.Wallets != nil {
		repo.Wallets = loadedRepo.Wallets
	}
	return nil
}

func (repo *WalletRepository) saveToFile() error {
	gob.Register(elliptic.P256())
	content, err := util.GobEncode(repo)
	if err != nil {
		return err
	}

	walletFile := walletFilePath(repo.dataDir, repo.nodeID)
	if err := os.WriteFile(walletFile, content, 0644); err != nil {
		return err
	}
	return nil
}

func (repo *WalletRepository) Destroy() error {
	walletFile := walletFilePath(repo.dataDir, repo.nodeID)
	if err := os.Remove(walletFile); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
