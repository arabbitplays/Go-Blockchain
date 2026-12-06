package blockchain

import (
	"testing"

	"example.com/blockchainApp/util"
)

func TestValidateAddressRejectsInvalidCharacters(t *testing.T) {
	wallet := NewWallet()
	address := string(wallet.GetAddress())

	if !ValidateAddress(address) {
		t.Fatalf("valid address %q was rejected", address)
	}

	invalid := address + "%"
	if ValidateAddress(invalid) {
		t.Fatalf("address with invalid character %q was accepted", invalid)
	}
	if pkh := GetPubKeyHashFromAddress([]byte(invalid)); pkh != nil {
		t.Fatalf("invalid address produced a pubkey hash: %x", pkh)
	}
	if decoded := util.Base58Decode([]byte(invalid)); decoded != nil {
		t.Fatalf("invalid base58 input decoded to %x", decoded)
	}
}
