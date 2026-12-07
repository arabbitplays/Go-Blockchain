package blockchain_client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRESTServerCommands(t *testing.T) {
	setup := setup(t)
	server := NewRESTServer(setup.service, ":0")

	// createwallet
	recorder := performRequest(t, server, http.MethodPost, "/wallet", "")
	if recorder.Code != http.StatusCreated {
		t.Fatalf("createwallet status = %d, want %d", recorder.Code, http.StatusCreated)
	}
	var created addressResponse
	decodeResponse(t, recorder, &created)
	if created.Address == "" {
		t.Fatal("createwallet returned an empty address")
	}

	// getbalance
	recorder = performRequest(t, server, http.MethodGet, "/balance?address="+setup.creationAddr, "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("getbalance status = %d, want %d", recorder.Code, http.StatusOK)
	}
	var balance balanceResponse
	decodeResponse(t, recorder, &balance)
	if balance.Balance != 10 {
		t.Fatalf("getbalance = %d, want 10", balance.Balance)
	}

	// alias + getbalance through the alias
	recorder = performRequest(t, server, http.MethodPost, "/aliases",
		`{"name":"alice","address":"`+setup.creationAddr+`"}`)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("alias status = %d, want %d", recorder.Code, http.StatusCreated)
	}
	recorder = performRequest(t, server, http.MethodGet, "/balance?address=alice", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("getbalance by alias status = %d, want %d", recorder.Code, http.StatusOK)
	}
	decodeResponse(t, recorder, &balance)
	if balance.Balance != 10 {
		t.Fatalf("getbalance by alias = %d, want 10", balance.Balance)
	}

	// send with mining
	recorder = performRequest(t, server, http.MethodPost, "/transactions",
		`{"from":"alice","to":"`+created.Address+`","amount":3,"mine":true}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("send status = %d, want %d: %s", recorder.Code, http.StatusOK, recorder.Body.String())
	}

	// getallbalances
	recorder = performRequest(t, server, http.MethodGet, "/balances", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("getallbalances status = %d, want %d", recorder.Code, http.StatusOK)
	}

	// listaddresses
	recorder = performRequest(t, server, http.MethodGet, "/addresses", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("listaddresses status = %d, want %d", recorder.Code, http.StatusOK)
	}
	var addresses addressesResponse
	decodeResponse(t, recorder, &addresses)
	if !containsString(addresses.Addresses, created.Address) {
		t.Fatalf("listaddresses missing %s: %v", created.Address, addresses.Addresses)
	}

	// listnodes
	recorder = performRequest(t, server, http.MethodGet, "/nodes", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("listnodes status = %d, want %d", recorder.Code, http.StatusOK)
	}
	var nodes nodesResponse
	decodeResponse(t, recorder, &nodes)
	if nodes.Nodes == nil {
		t.Fatal("listnodes returned a nil nodes list, want an empty list")
	}

	// printchain
	recorder = performRequest(t, server, http.MethodGet, "/chain", "")
	if recorder.Code != http.StatusOK {
		t.Fatalf("printchain status = %d, want %d", recorder.Code, http.StatusOK)
	}
	var chain chainResponse
	decodeResponse(t, recorder, &chain)
	if len(chain.Blocks) < 2 {
		t.Fatalf("printchain returned %d blocks, want at least 2", len(chain.Blocks))
	}

	// reindexutxo
	recorder = performRequest(t, server, http.MethodPost, "/reindex", "")
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("reindex status = %d, want %d", recorder.Code, http.StatusNoContent)
	}

	// wrong method is rejected by the method-aware mux
	recorder = performRequest(t, server, http.MethodGet, "/wallet", "")
	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET /wallet status = %d, want %d", recorder.Code, http.StatusMethodNotAllowed)
	}
}

func performRequest(t *testing.T, server *RESTServer, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()

	var reader *strings.Reader
	if body == "" {
		reader = strings.NewReader("")
	} else {
		reader = strings.NewReader(body)
	}

	request := httptest.NewRequest(method, path, reader)
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	server.Handler().ServeHTTP(recorder, request)
	return recorder
}

func decodeResponse(t *testing.T, recorder *httptest.ResponseRecorder, target any) {
	t.Helper()

	if err := json.NewDecoder(recorder.Body).Decode(target); err != nil {
		t.Fatalf("decoding response failed: %v", err)
	}
}

func containsString(values []string, wanted string) bool {
	for _, value := range values {
		if value == wanted {
			return true
		}
	}
	return false
}
