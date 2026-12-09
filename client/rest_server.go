package client

import (
	"log"
	"net/http"
)

// RESTServer exposes the services as a JSON REST API. Route handling lives in
// the service-specific controllers; the server only registers and dispatches
// them.
type RESTServer struct {
	address     string
	mux         *http.ServeMux
	controllers []restController
}

type restController interface {
	register(*http.ServeMux)
}

func NewRESTServer(services *Services, address string) *RESTServer {
	server := &RESTServer{
		address: address,
		mux:     http.NewServeMux(),
		controllers: []restController{
			NewBlockchainController(services.Blockchain, services.Wallets),
			NewWalletController(services.Wallets),
			NewAddressController(services.Addresses),
			NewNodeController(services.Nodes),
		},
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
	for _, controller := range server.controllers {
		controller.register(server.mux)
	}
}
