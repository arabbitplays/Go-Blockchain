package blockchain

import (
	"bytes"
	"encoding/gob"
	"testing"
)

// gob assigns type IDs from a process-global registry, so gob output is not
// stable across processes. Transaction hashing must therefore not depend on
// gob encoding. This test advances the global gob registry and checks that a
// transaction hash does not change.
func TestTransactionHashStableAcrossGobRegistration(t *testing.T) {
	wallet, err := NewWallet()
	if err != nil {
		t.Fatalf("NewWallet: %v", err)
	}
	options := NewDefaultOptions()
	bc := &Blockchain{options: options}
	tx, err := bc.NewCoinbaseTX(wallet.GetAddress(), "fixed coinbase data")
	if err != nil {
		t.Fatalf("NewCoinbaseTX: %v", err)
	}
	before := tx.hash()

	var buffer bytes.Buffer
	encoder := gob.NewEncoder(&buffer)
	if err := encoder.Encode(struct{ A, B int }{1, 2}); err != nil {
		t.Fatalf("encoding test value failed: %v", err)
	}
	if err := encoder.Encode([]map[string]int{{"x": 1}}); err != nil {
		t.Fatalf("encoding test value failed: %v", err)
	}

	after := tx.hash()
	if !bytes.Equal(before, after) {
		t.Fatalf("transaction hash changed after gob type registration: %x != %x", before, after)
	}
}

func TestVerifyMissingReferencedTransaction(t *testing.T) {
	wallet, err := NewWallet()
	if err != nil {
		t.Fatalf("NewWallet: %v", err)
	}
	missingID := bytes.Repeat([]byte{0x01}, 32)

	input := TXInput{
		TxID:      missingID,
		Vout:      0,
		Signature: make([]byte, 2*coordinateSize),
		PubKey:    wallet.PublicKey,
	}
	output := TXOutput{Value: 5, PubKeyHash: HashPubKey(wallet.PublicKey)}
	tx := Transaction{nil, []TXInput{input}, []TXOutput{output}}
	tx.ID = tx.hash()

	if tx.verify(map[string]Transaction{}) {
		t.Fatal("verify accepted a transaction whose referenced output is missing")
	}
}
