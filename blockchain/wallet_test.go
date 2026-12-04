package blockchain

import "testing"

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
	if decoded := Base58Decode([]byte(invalid)); decoded != nil {
		t.Fatalf("invalid base58 input decoded to %x", decoded)
	}
}

func TestNewCoinbaseTXRejectsInvalidAddress(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("NewCoinbaseTX accepted an invalid address")
		}
	}()

	NewCoinbaseTX("not a valid address", "")
}
