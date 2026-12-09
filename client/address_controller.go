package client

import (
	"errors"
	"net/http"
	"strings"

	"example.com/blockchainApp/blockchain"
)

// AddressController exposes CRUD operations for the named address book.
type AddressController struct {
	service *AddressService
}

func NewAddressController(service *AddressService) *AddressController {
	return &AddressController{service: service}
}

func (controller *AddressController) register(mux *http.ServeMux) {
	mux.HandleFunc("GET /aliases", controller.listAliases)
	mux.HandleFunc("GET /aliases/{name}", controller.getAlias)
	mux.HandleFunc("POST /aliases", controller.createAlias)
	mux.HandleFunc("PUT /aliases/{name}", controller.updateAlias)
	mux.HandleFunc("DELETE /aliases/{name}", controller.deleteAlias)
}

func (controller *AddressController) listAliases(w http.ResponseWriter, r *http.Request) {
	stored := controller.service.List()
	aliases := make([]aliasResponse, 0, len(stored))
	for _, address := range stored {
		aliases = append(aliases, newAliasResponse(address))
	}

	writeJSON(w, http.StatusOK, aliasesResponse{Aliases: aliases})
}

func (controller *AddressController) getAlias(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.PathValue("name"))

	address, err := controller.service.Get(name)
	if errors.Is(err, ErrAddressNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusOK, newAliasResponse(address))
}

func (controller *AddressController) createAlias(w http.ResponseWriter, r *http.Request) {
	var request aliasRequest
	if !decodeJSON(w, r, &request) {
		return
	}

	address, err := controller.service.Create(request.Name, request.Address)
	if errors.Is(err, ErrAddressExists) {
		writeError(w, http.StatusConflict, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusCreated, newAliasResponse(address))
}

func (controller *AddressController) updateAlias(w http.ResponseWriter, r *http.Request) {
	var request aliasRequest
	if !decodeJSON(w, r, &request) {
		return
	}

	name := strings.TrimSpace(r.PathValue("name"))
	address, err := controller.service.Update(name, request.Address)
	if errors.Is(err, ErrAddressNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	writeJSON(w, http.StatusOK, newAliasResponse(address))
}

func (controller *AddressController) deleteAlias(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.PathValue("name"))

	if err := controller.service.Delete(name); errors.Is(err, ErrAddressNotFound) {
		writeError(w, http.StatusNotFound, err)
		return
	} else if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

type aliasRequest struct {
	Name    string                      `json:"name"`
	Address blockchain.BlockchainAddress `json:"address"`
}

type aliasResponse struct {
	Name    string                      `json:"name"`
	Address blockchain.BlockchainAddress `json:"address"`
}

type aliasesResponse struct {
	Aliases []aliasResponse `json:"aliases"`
}

func newAliasResponse(address Address) aliasResponse {
	return aliasResponse{
		Name:    address.Name,
		Address: address.Address,
	}
}
