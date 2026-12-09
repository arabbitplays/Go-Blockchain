package client

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	"example.com/blockchainApp/blockchain"
)

var (
	ErrAddressNotFound = errors.New("address not found")
	ErrAddressExists   = errors.New("address already exists")
)

// AddressService manages the named address book and resolves aliases.
type AddressService struct {
	mu   sync.RWMutex
	book *AddressBook
}

func NewAddressService(dataDir string) (*AddressService, error) {
	book, err := NewAddressBook(dataDir)
	if err != nil {
		return nil, err
	}
	return &AddressService{book: book}, nil
}

// List returns all stored addresses sorted by name.
func (service *AddressService) List() []Address {
	service.mu.RLock()
	defer service.mu.RUnlock()

	stored := service.book.GetAddresses()
	addresses := make([]Address, 0, len(stored))
	for _, address := range stored {
		addresses = append(addresses, *address)
	}

	sort.Slice(addresses, func(i, j int) bool {
		return addresses[i].Name < addresses[j].Name
	})

	return addresses
}

// Get returns a single stored address by name.
func (service *AddressService) Get(name string) (Address, error) {
	service.mu.RLock()
	defer service.mu.RUnlock()

	address := service.book.GetAddress(strings.TrimSpace(name))
	if address == nil {
		return Address{}, ErrAddressNotFound
	}

	return *address, nil
}

// Create stores a new address. It fails if the name is already in use.
func (service *AddressService) Create(name string, address blockchain.BlockchainAddress) (Address, error) {
	name, address, err := validateAddressEntry(name, address)
	if err != nil {
		return Address{}, err
	}

	service.mu.Lock()
	defer service.mu.Unlock()

	if service.book.GetAddress(name) != nil {
		return Address{}, ErrAddressExists
	}

	if err := service.book.AddNewAddress(name, address); err != nil {
		return Address{}, err
	}
	return Address{Name: name, Address: address}, nil
}

// Update replaces the address stored under name.
func (service *AddressService) Update(name string, address blockchain.BlockchainAddress) (Address, error) {
	name, address, err := validateAddressEntry(name, address)
	if err != nil {
		return Address{}, err
	}

	service.mu.Lock()
	defer service.mu.Unlock()

	updated, err := service.book.UpdateAddress(name, address)
	if err != nil {
		return Address{}, err
	}
	if !updated {
		return Address{}, ErrAddressNotFound
	}

	return Address{Name: name, Address: address}, nil
}

// Set creates or replaces an address. It is used by the console alias command.
func (service *AddressService) Set(name string, address blockchain.BlockchainAddress) error {
	name, address, err := validateAddressEntry(name, address)
	if err != nil {
		return err
	}

	service.mu.Lock()
	defer service.mu.Unlock()

	return service.book.AddNewAddress(name, address)
}

// Delete removes the address stored under name.
func (service *AddressService) Delete(name string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("name is required")
	}

	service.mu.Lock()
	defer service.mu.Unlock()

	deleted, err := service.book.DeleteAddress(name)
	if err != nil {
		return err
	}
	if !deleted {
		return ErrAddressNotFound
	}

	return nil
}

// Resolve returns the stored address for name, or parses name as a blockchain
// address when it is not an alias.
func (service *AddressService) Resolve(name string) blockchain.BlockchainAddress {
	service.mu.RLock()
	defer service.mu.RUnlock()

	address := service.book.GetAddress(name)
	if address == nil {
		return blockchain.BlockchainAddress(strings.TrimSpace(name))
	}

	return address.Address
}

func validateAddressEntry(name string, address blockchain.BlockchainAddress) (string, blockchain.BlockchainAddress, error) {
	name = strings.TrimSpace(name)
	address = blockchain.BlockchainAddress(strings.TrimSpace(string(address)))

	if name == "" {
		return "", "", fmt.Errorf("name is required")
	}
	if !address.Validate() {
		return "", "", fmt.Errorf("invalid address %q", address)
	}

	return name, address, nil
}
