package blockchain_client

import (
	"log"
	"os"
	"path/filepath"

	"example.com/blockchainApp/util"
)

type Address struct {
	Name    string
	Address string
}

type AddressBook struct {
	dataDir   string
	Addresses map[string]*Address
}

const bookFile = "address_book.dat"

func NewAddressBook(dataDir, nodeID string) *AddressBook {
	book := AddressBook{dataDir: dataDir, Addresses: make(map[string]*Address)}
	book.loadFromFile()
	return &book
}

func (book *AddressBook) GetAddresses() []*Address {
	var addresses []*Address
	for _, address := range book.Addresses {
		addresses = append(addresses, address)
	}
	return addresses
}

func (book *AddressBook) AddNewAddress(name string, bcAddress string) {
	address := Address{Name: name, Address: bcAddress}

	book.Addresses[name] = &address
	book.saveToFile()
}

func (book *AddressBook) GetAddress(name string) *Address {
	return book.Addresses[name]
}

func (book *AddressBook) UpdateAddress(name string, bcAddress string) bool {
	if _, ok := book.Addresses[name]; !ok {
		return false
	}

	address := Address{Name: name, Address: bcAddress}
	book.Addresses[name] = &address
	book.saveToFile()
	return true
}

func (book *AddressBook) DeleteAddress(name string) bool {
	if _, ok := book.Addresses[name]; !ok {
		return false
	}

	delete(book.Addresses, name)
	book.saveToFile()
	return true
}

func (book *AddressBook) loadFromFile() error {
	bookPath := filepath.Join(book.dataDir, bookFile)
	if _, err := os.Stat(bookPath); os.IsNotExist(err) {
		return err
	}

	fileContent, err := os.ReadFile(bookPath)
	if err != nil {
		log.Panic(err)
	}

	loadedRepo, err := util.GobDecode[AddressBook](fileContent)
	if err != nil {
		log.Panic(err)
	}

	book.Addresses = loadedRepo.Addresses

	return nil
}

func (book AddressBook) saveToFile() {
	content, err := util.GobEncode(book)
	if err != nil {
		log.Panic(err)
	}

	bookPath := filepath.Join(book.dataDir, bookFile)
	if err := os.WriteFile(bookPath, content, 0644); err != nil {
		log.Panic(err)
	}
}

func (book AddressBook) Destroy() {
	bookPath := filepath.Join(book.dataDir, bookFile)
	os.Remove(bookPath)
}
