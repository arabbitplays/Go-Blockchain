package blockchain_client

import (
	"fmt"

	"example.com/blockchainApp/blockchain"
	"example.com/blockchainApp/blockchain_network"
)

type BlockchainService struct {
	dataDir     string
	nodeID      string
	blockchain  *blockchain.Blockchain
	utxoSet     *blockchain.UTXOSet
	node        *blockchain_network.Node
	addressBook *AddressBook
}

func NewBlockchainService(dataDir string, nodeID string, node *blockchain_network.Node) *BlockchainService {
	return &BlockchainService{
		dataDir:     dataDir,
		nodeID:      nodeID,
		blockchain:  node.Blockchain(),
		utxoSet:     node.UTXOSet(),
		node:        node,
		addressBook: NewAddressBook(dataDir, nodeID),
	}
}

func (service *BlockchainService) Balance(address string) (int, error) {
	address = service.resolveAddress(address)

	if !blockchain.ValidateAddress(address) {
		return 0, fmt.Errorf("address %q is not valid", address)
	}

	publicKeyHash := blockchain.GetPubKeyHashFromAddress([]byte(address))
	unspentOutputs, err := service.utxoSet.FindUnspentOutputs(publicKeyHash)
	if err != nil {
		return 0, err
	}

	balance := 0
	for _, out := range unspentOutputs {
		balance += out.Value
	}

	return balance, nil
}

func (service *BlockchainService) Addresses() []string {
	walletRepo := blockchain.NewWalletRepo(service.dataDir, service.nodeID)
	return walletRepo.GetAddresses()
}

// ListNodes returns the addresses of all nodes this node knows about.
func (service *BlockchainService) ListNodes() []string {
	if service.node == nil {
		return []string{}
	}
	return service.node.NodeAddresses()
}

func (service *BlockchainService) CreateWallet() string {
	walletRepo := blockchain.NewWalletRepo(service.dataDir, service.nodeID)
	wallet := walletRepo.CreateNewWallet()

	return string(wallet.GetAddress())
}

func (service *BlockchainService) AddAlias(name, address string) error {
	if name == "" {
		return fmt.Errorf("-name is required")
	}
	if !blockchain.ValidateAddress(address) {
		return fmt.Errorf("invalid address %q", address)
	}

	service.addressBook.AddNewAddress(name, address)
	return nil
}

// ChainBlock pairs a block with its proof-of-work result for display.
type ChainBlock struct {
	Block            *blockchain.Block
	ProofOfWorkValid bool
}

func (service *BlockchainService) Blocks() []ChainBlock {
	var blocks []ChainBlock
	iter := service.blockchain.Iterator()

	for {
		block := iter.Next()
		blocks = append(blocks, ChainBlock{
			Block:            block,
			ProofOfWorkValid: service.blockchain.VerifyProofOfWork(block),
		})

		if len(block.PrevBlockHash) == 0 {
			break
		}
	}

	return blocks
}

func (service *BlockchainService) ReindexUTXO() error {
	return service.utxoSet.Reindex()
}

func (service *BlockchainService) Send(from string, to string, amount int, mineInstantly bool) error {
	if !mineInstantly && service.node == nil {
		return fmt.Errorf("send without -mine requires a running node")
	}

	from = service.resolveAddress(from)
	to = service.resolveAddress(to)

	walletRepo := blockchain.NewWalletRepo(service.dataDir, service.nodeID)
	wallet := walletRepo.GetWallet(from)
	tx, err := blockchain.NewUTXOTransaction(&wallet, to, amount, service.blockchain)
	if err != nil {
		return err
	}

	if mineInstantly {
		cbtx := service.blockchain.NewCoinbaseTX(from, "")
		block, err := service.blockchain.MineBlock([]*blockchain.Transaction{cbtx, tx})
		if err != nil {
			return err
		}

		// TODO bundle these into one transaction or add tip marker to utxo set
		if err := service.blockchain.AddBlock(block); err != nil {
			return err
		}
		return service.utxoSet.Update(block)
	}

	service.node.SendTransactionCommand(service.node.PrimaryNode(), tx)
	return nil
}

// if in is found in the address book, it is treated as an alias and resolved, if not it is treated as a pure address
func (service *BlockchainService) resolveAddress(in string) string {
	addr := service.addressBook.GetAddress(in)
	if addr == nil {
		return in
	}
	return addr.Address
}
