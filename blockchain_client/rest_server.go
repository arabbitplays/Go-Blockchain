package blockchain_client

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"example.com/blockchainApp/blockchain"
)

const restMaxBodyBytes = 1 << 20

// RESTServer exposes the console commands as a small JSON REST API.
//
//	POST /wallet        createwallet
//	GET  /addresses     listaddresses
//	GET  /nodes         listnodes
//	GET  /balance       getbalance -address ADDRESS     (ADDRESS may be an alias)
//	GET  /balances      getallbalances
//	GET  /chain         printchain
//	POST /reindex       reindexutxo
//	POST /transactions  send -from FROM -to TO -amount AMOUNT -mine
//	POST /aliases       alias -name NAME -address ADDRESS
type RESTServer struct {
	service *BlockchainService
	address string
	mux     *http.ServeMux
}

func NewRESTServer(service *BlockchainService, address string) *RESTServer {
	server := &RESTServer{
		service: service,
		address: address,
		mux:     http.NewServeMux(),
	}
	server.registerRoutes()
	return server
}

// Handler returns the HTTP handler, useful for embedding or testing.
func (server *RESTServer) Handler() http.Handler {
	return server.mux
}

// Run starts the HTTP listener. Start the BlockchainService separately if the
// peer-to-peer node should run as well.
func (server *RESTServer) Run() error {
	log.Printf("REST server listening on %s", server.address)
	return http.ListenAndServe(server.address, server.mux)
}

func (server *RESTServer) registerRoutes() {
	server.mux.HandleFunc("POST /wallet", server.handleCreateWallet)
	server.mux.HandleFunc("GET /addresses", server.handleListAddresses)
	server.mux.HandleFunc("GET /nodes", server.handleListNodes)
	server.mux.HandleFunc("GET /balance", server.handleGetBalance)
	server.mux.HandleFunc("GET /balances", server.handleGetAllBalances)
	server.mux.HandleFunc("GET /chain", server.handlePrintChain)
	server.mux.HandleFunc("POST /reindex", server.handleReindexUTXO)
	server.mux.HandleFunc("POST /transactions", server.handleSend)
	server.mux.HandleFunc("POST /aliases", server.handleAddAlias)
}

func (server *RESTServer) handleCreateWallet(w http.ResponseWriter, r *http.Request) {
	address := server.service.CreateWallet()
	writeJSON(w, http.StatusCreated, addressResponse{Address: address})
}

func (server *RESTServer) handleListAddresses(w http.ResponseWriter, r *http.Request) {
	addresses := server.service.Addresses()
	if addresses == nil {
		addresses = []string{}
	}

	writeJSON(w, http.StatusOK, addressesResponse{Addresses: addresses})
}

func (server *RESTServer) handleListNodes(w http.ResponseWriter, r *http.Request) {
	nodes := server.service.ListNodes()
	if nodes == nil {
		nodes = []string{}
	}

	writeJSON(w, http.StatusOK, nodesResponse{Nodes: nodes})
}

func (server *RESTServer) handleGetBalance(w http.ResponseWriter, r *http.Request) {
	address := strings.TrimSpace(r.URL.Query().Get("address"))
	if address == "" {
		writeError(w, http.StatusBadRequest, errors.New("address query parameter is required"))
		return
	}

	balance, err := server.service.Balance(address)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusOK, balanceResponse{Address: address, Balance: balance})
}

func (server *RESTServer) handleGetAllBalances(w http.ResponseWriter, r *http.Request) {
	addresses := server.service.Addresses()
	balances := make([]balanceResponse, 0, len(addresses))

	for _, address := range addresses {
		balance, err := server.service.Balance(address)
		if err != nil {
			balances = append(balances, balanceResponse{Address: address, Error: err.Error()})
			continue
		}

		balances = append(balances, balanceResponse{Address: address, Balance: balance})
	}

	writeJSON(w, http.StatusOK, balancesResponse{Balances: balances})
}

func (server *RESTServer) handlePrintChain(w http.ResponseWriter, r *http.Request) {
	chainBlocks := server.service.Blocks()
	blocks := make([]blockResponse, 0, len(chainBlocks))

	for _, chainBlock := range chainBlocks {
		blocks = append(blocks, newBlockResponse(chainBlock))
	}

	writeJSON(w, http.StatusOK, chainResponse{Blocks: blocks})
}

func (server *RESTServer) handleReindexUTXO(w http.ResponseWriter, r *http.Request) {
	if err := server.service.ReindexUTXO(); err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (server *RESTServer) handleSend(w http.ResponseWriter, r *http.Request) {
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
	if !server.hasWallet(from) {
		writeError(w, http.StatusBadRequest, errors.New("from address is not a known wallet address or alias"))
		return
	}

	if err := server.service.Send(from, to, request.Amount, request.Mine); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusOK, statusResponse{Status: "accepted"})
}

func (server *RESTServer) handleAddAlias(w http.ResponseWriter, r *http.Request) {
	var request aliasRequest
	if !decodeJSON(w, r, &request) {
		return
	}

	name := strings.TrimSpace(request.Name)
	address := strings.TrimSpace(request.Address)

	if err := server.service.AddAlias(name, address); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusCreated, aliasResponse{Name: name, Address: address})
}

func (server *RESTServer) hasWallet(address string) bool {
	resolved := server.service.resolveAddress(address)
	for _, walletAddress := range server.service.Addresses() {
		if walletAddress == resolved {
			return true
		}
	}
	return false
}

type sendRequest struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Amount int    `json:"amount"`
	Mine   bool   `json:"mine"`
}

type aliasRequest struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

type addressResponse struct {
	Address string `json:"address"`
}

type addressesResponse struct {
	Addresses []string `json:"addresses"`
}

type nodesResponse struct {
	Nodes []string `json:"nodes"`
}

type balanceResponse struct {
	Address string `json:"address"`
	Balance int    `json:"balance"`
	Error   string `json:"error,omitempty"`
}

type balancesResponse struct {
	Balances []balanceResponse `json:"balances"`
}

type statusResponse struct {
	Status string `json:"status"`
}

type aliasResponse struct {
	Name    string `json:"name"`
	Address string `json:"address"`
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
	inputs := make([]inputResponse, 0, len(tx.Vin))
	for _, in := range tx.Vin {
		inputs = append(inputs, inputResponse{
			TxID:      hex.EncodeToString(in.TxID),
			Vout:      in.Vout,
			Signature: hex.EncodeToString(in.Signature),
			PubKey:    hex.EncodeToString(in.PubKey),
		})
	}

	outputs := make([]outputResponse, 0, len(tx.Vout))
	for _, out := range tx.Vout {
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

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, restMaxBodyBytes)

	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return false
	}

	return true
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if payload == nil {
		return
	}

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		log.Printf("rest: encoding response failed: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}
