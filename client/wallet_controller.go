package client

import "net/http"

// WalletController exposes wallet operations.
type WalletController struct {
	service *WalletService
}

func NewWalletController(service *WalletService) *WalletController {
	return &WalletController{service: service}
}

func (controller *WalletController) register(mux *http.ServeMux) {
	mux.HandleFunc("POST /wallet", controller.createWallet)
	mux.HandleFunc("GET /addresses", controller.listAddresses)
}

func (controller *WalletController) createWallet(w http.ResponseWriter, r *http.Request) {
	address, err := controller.service.Create()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, addressResponse{Address: string(address)})
}

func (controller *WalletController) listAddresses(w http.ResponseWriter, r *http.Request) {
	addresses := controller.service.List()
	if addresses == nil {
		addresses = []string{}
	}
	writeJSON(w, http.StatusOK, addressesResponse{Addresses: addresses})
}

type addressResponse struct {
	Address string `json:"address"`
}

type addressesResponse struct {
	Addresses []string `json:"addresses"`
}
