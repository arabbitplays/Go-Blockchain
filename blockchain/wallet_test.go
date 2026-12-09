package blockchain

import (
	"testing"

	"example.com/blockchainApp/util"
)

func TestBlockchainAddressValidateRejectsInvalidCharacters(t *testing.T) {
	wallet, err := NewWallet()
	if err != nil {
		t.Fatalf("NewWallet: %v", err)
	}
	address := wallet.GetAddress()

	if !address.Validate() {
		t.Fatalf("valid address %q was rejected", address)
	}

	invalid := BlockchainAddress(string(address) + "%")
	if invalid.Validate() {
		t.Fatalf("address with invalid character %q was accepted", invalid)
	}
	if pkh := invalid.GetPublicKeyHash(); pkh != nil {
		t.Fatalf("invalid address produced a pubkey hash: %x", pkh)
	}
	if decoded := util.Base58Decode([]byte(invalid)); decoded != nil {
		t.Fatalf("invalid base58 input decoded to %x", decoded)
	}
}
