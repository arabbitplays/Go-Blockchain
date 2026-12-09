package client

import (
	"errors"
	"sort"
	"sync"

	"example.com/blockchainApp/blockchain"
)

var (
	ErrWalletNotFound = errors.New("wallet for given address not found")
)

// WalletService manages wallets and the private keys owned by this node.
type WalletService struct {
	mu             sync.RWMutex
	walletRepo     *blockchain.WalletRepository
	addressService *AddressService
}

func NewWalletService(dataDir, nodeID string, addressService *AddressService) (*WalletService, error) {
	if addressService == nil {
		return nil, errors.New("address service is required")
	}
	repo, err := blockchain.NewWalletRepository(dataDir, nodeID)
	if err != nil {
		return nil, err
	}
	return &WalletService{walletRepo: repo, addressService: addressService}, nil
}

// List returns all addresses of stored wallets sorted by address.
func (service *WalletService) List() []blockchain.BlockchainAddress {
	service.mu.RLock()
	addresses := service.walletRepo.GetAddresses()
	service.mu.RUnlock()

	sort.Slice(addresses, func(i, j int) bool {
		return string(addresses[i]) < string(addresses[j])
	})

	return addresses
}

// HasWallet reports whether address or its alias belongs to this node's wallet.
func (service *WalletService) Has(address string) (bool, error) {
	_, err := service.get(address)
	if err != nil {
		if errors.Is(err, ErrWalletNotFound) {
			return false, nil
		}
		return false, nil
	}

	return true, nil
}

func (service *WalletService) get(address string) (*blockchain.Wallet, error) {
	resolved := service.addressService.Resolve(address)

	service.mu.RLock()
	wallet, ok := service.walletRepo.GetWallet(resolved)
	service.mu.RUnlock()
	if !ok {
		return nil, ErrWalletNotFound
	}

	return wallet, nil
}

// Create stores a new wallet and returns the newly created blockchain address.
func (service *WalletService) Create() (blockchain.BlockchainAddress, error) {
	service.mu.Lock()
	defer service.mu.Unlock()

	wallet, err := service.walletRepo.CreateNewWallet()
	if err != nil {
		return "", err
	}

	return wallet.GetAddress(), nil
}
