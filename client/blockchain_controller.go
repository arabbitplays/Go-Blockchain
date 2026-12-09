package client

import (
	"encoding/hex"
	"errors"
	"net/http"
	"strings"

	"example.com/blockchainApp/blockchain"
)

// BlockchainController exposes blockchain query and transaction operations.
type BlockchainController struct {
	service       *BlockchainService
	walletService *WalletService
}

func NewBlockchainController(service *BlockchainService, walletService *WalletService) *BlockchainController {
	return &BlockchainController{service: service, walletService: walletService}
}

func (controller *BlockchainController) register(mux *http.ServeMux) {
	mux.HandleFunc("GET /balance", controller.getBalance)
	mux.HandleFunc("GET /balances", controller.getAllBalances)
	mux.HandleFunc("GET /chain", controller.printChain)
	mux.HandleFunc("POST /reindex", controller.reindexUTXO)
	mux.HandleFunc("POST /transactions", controller.send)
}

func (controller *BlockchainController) getBalance(w http.ResponseWriter, r *http.Request) {
	address := blockchain.BlockchainAddress(strings.TrimSpace(r.URL.Query().Get("address")))
	if address == "" {
		writeError(w, http.StatusBadRequest, errors.New("address query parameter is required"))
		return
	}

	balance, err := controller.service.Balance(string(address))
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusOK, balanceResponse{Address: address, Balance: balance})
}

func (controller *BlockchainController) getAllBalances(w http.ResponseWriter, r *http.Request) {
	addresses := controller.walletService.List()
	balances := make([]balanceResponse, 0, len(addresses))

	for _, address := range addresses {
		balance, err := controller.service.Balance(string(address))
		if err != nil {
			balances = append(balances, balanceResponse{Address: address, Error: err.Error()})
			continue
		}

		balances = append(balances, balanceResponse{Address: address, Balance: balance})
	}

	writeJSON(w, http.StatusOK, balancesResponse{Balances: balances})
}

func (controller *BlockchainController) printChain(w http.ResponseWriter, r *http.Request) {
	chainBlocks, err := controller.service.Blocks()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	blocks := make([]blockResponse, 0, len(chainBlocks))

	for _, chainBlock := range chainBlocks {
		blocks = append(blocks, newBlockResponse(chainBlock))
	}

	writeJSON(w, http.StatusOK, chainResponse{Blocks: blocks})
}

func (controller *BlockchainController) reindexUTXO(w http.ResponseWriter, r *http.Request) {
	if err := controller.service.ReindexUTXO(); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (controller *BlockchainController) send(w http.ResponseWriter, r *http.Request) {
	var request sendRequest
	if !decodeJSON(w, r, &request) {
		return
	}

	from := strings.TrimSpace(request.From)
	to := strings.TrimSpace(request.To)

	if from == "" || to == "" {
		writeError(w, http.StatusBadRequest, errors.New("from and to are required"))
		return
	}
	if request.Amount <= 0 {
		writeError(w, http.StatusBadRequest, errors.New("amount must be greater than zero"))
		return
	}
	hasWallet, err := controller.walletService.Has(from)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	if !hasWallet {
		writeError(w, http.StatusBadRequest, errors.New("from address is not a known wallet address or alias"))
		return
	}

	if err := controller.service.Send(from, to, request.Amount); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusOK, statusResponse{Status: "accepted"})
}

type sendRequest struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Amount int    `json:"amount"`
}

type balanceResponse struct {
	Address blockchain.BlockchainAddress `json:"address"`
	Balance int                          `json:"balance"`
	Error   string                       `json:"error,omitempty"`
}

type balancesResponse struct {
	Balances []balanceResponse `json:"balances"`
}

type statusResponse struct {
	Status string `json:"status"`
}

type chainResponse struct {
	Blocks []blockResponse `json:"blocks"`
}

type blockResponse struct {
	Height           int                   `json:"height"`
	Timestamp        int64                 `json:"timestamp"`
	Hash             string                `json:"hash"`
	PrevBlockHash    string                `json:"prev_block_hash"`
	Nonce            int                   `json:"nonce"`
	ProofOfWorkValid bool                  `json:"proof_of_work_valid"`
	Transactions     []transactionResponse `json:"transactions"`
}

type transactionResponse struct {
	ID   string           `json:"id"`
	Vin  []inputResponse  `json:"vin"`
	Vout []outputResponse `json:"vout"`
}

type inputResponse struct {
	TxID      string `json:"tx_id"`
	Vout      int    `json:"vout"`
	Signature string `json:"signature,omitempty"`
	PubKey    string `json:"pub_key,omitempty"`
}

type outputResponse struct {
	Value      int    `json:"value"`
	PubKeyHash string `json:"pub_key_hash"`
}

func newBlockResponse(chainBlock ChainBlock) blockResponse {
	block := chainBlock.Block

	transactions := make([]transactionResponse, 0, len(block.Transactions))
	for _, tx := range block.Transactions {
		transactions = append(transactions, newTransactionResponse(tx))
	}

	return blockResponse{
		Height:           block.Height,
		Timestamp:        block.Timestamp,
		Hash:             hex.EncodeToString(block.Hash),
		PrevBlockHash:    hex.EncodeToString(block.PrevBlockHash),
		Nonce:            block.Nonce,
		ProofOfWorkValid: chainBlock.ProofOfWorkValid,
		Transactions:     transactions,
	}
}

func newTransactionResponse(tx *blockchain.Transaction) transactionResponse {
	inputs := make([]inputResponse, 0, len(tx.Inputs))
	for _, in := range tx.Inputs {
		inputs = append(inputs, inputResponse{
			TxID:      hex.EncodeToString(in.TxID),
			Vout:      in.Vout,
			Signature: hex.EncodeToString(in.Signature),
			PubKey:    hex.EncodeToString(in.PubKey),
		})
	}

	outputs := make([]outputResponse, 0, len(tx.Outputs))
	for _, out := range tx.Outputs {
		outputs = append(outputs, outputResponse{
			Value:      out.Value,
			PubKeyHash: hex.EncodeToString(out.PubKeyHash),
		})
	}

	return transactionResponse{
		ID:   hex.EncodeToString(tx.ID),
		Vin:  inputs,
		Vout: outputs,
	}
}
