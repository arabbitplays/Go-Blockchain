package client

import (
	"errors"
	"example.com/blockchainApp/blockchain"
	"fmt"
	"os"
	"path/filepath"

	"example.com/blockchainApp/util"
)

type Address struct {
	Name    string
	Address blockchain.BlockchainAddress
}

type AddressBook struct {
	dataDir   string
	Addresses map[string]*Address
}

const bookFile = "address_book.dat"

func NewAddressBook(dataDir string) (*AddressBook, error) {
	book := &AddressBook{dataDir: dataDir, Addresses: make(map[string]*Address)}
	if err := book.loadFromFile(); err != nil {
		return nil, fmt.Errorf("load address book: %w", err)
	}
	return book, nil
}

func (book *AddressBook) GetAddresses() []*Address {
	addresses := make([]*Address, 0, len(book.Addresses))
	for _, address := range book.Addresses {
		addresses = append(addresses, address)
	}
	return addresses
}

func (book *AddressBook) AddNewAddress(name string, bcAddress blockchain.BlockchainAddress) error {
	address := Address{Name: name, Address: bcAddress}
	book.Addresses[name] = &address
	if err := book.saveToFile(); err != nil {
		return fmt.Errorf("save address book: %w", err)
	}
	return nil
}

func (book *AddressBook) GetAddress(name string) *Address {
	return book.Addresses[name]
}

func (book *AddressBook) UpdateAddress(name string, bcAddress blockchain.BlockchainAddress) (bool, error) {
	if _, ok := book.Addresses[name]; !ok {
		return false, nil
	}

	address := Address{Name: name, Address: bcAddress}
	book.Addresses[name] = &address
	if err := book.saveToFile(); err != nil {
		return false, fmt.Errorf("save address book: %w", err)
	}
	return true, nil
}

func (book *AddressBook) DeleteAddress(name string) (bool, error) {
	if _, ok := book.Addresses[name]; !ok {
		return false, nil
	}

	delete(book.Addresses, name)
	if err := book.saveToFile(); err != nil {
		return false, fmt.Errorf("save address book: %w", err)
	}
	return true, nil
}

func (book *AddressBook) loadFromFile() error {
	bookPath := filepath.Join(book.dataDir, bookFile)
	fileContent, err := os.ReadFile(bookPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}

	loadedRepo, err := util.GobDecode[AddressBook](fileContent)
	if err != nil {
		return err
	}

	if loadedRepo.Addresses != nil {
		book.Addresses = loadedRepo.Addresses
	}
	return nil
}

func (book *AddressBook) saveToFile() error {
	content, err := util.GobEncode(book)
	if err != nil {
		return err
	}

	bookPath := filepath.Join(book.dataDir, bookFile)
	if err := os.WriteFile(bookPath, content, 0644); err != nil {
		return err
	}
	return nil
}

func (book *AddressBook) Destroy() error {
	bookPath := filepath.Join(book.dataDir, bookFile)
	if err := os.Remove(bookPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
