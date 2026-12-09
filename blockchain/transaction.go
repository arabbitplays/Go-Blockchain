package blockchain

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
)

type Transaction struct {
	ID      []byte
	Inputs  []TXInput
	Outputs []TXOutput
}

// hashableData returns a canonical, deterministic encoding of the transaction
// contents (excluding the ID).
//
// This must not use gob: gob assigns type IDs from a process-global registry,
// so the same value can encode to different bytes in different processes.
// Hashing gob output makes transaction IDs, signatures and block hashes
// unstable across nodes.
func (tx *Transaction) hashableData() []byte {
	var buf bytes.Buffer

	writeInt64(&buf, int64(len(tx.Inputs)))
	for _, in := range tx.Inputs {
		writeBytes(&buf, in.TxID)
		writeInt64(&buf, int64(in.Vout))
		writeBytes(&buf, in.Signature)
		writeBytes(&buf, in.PubKey)
	}

	writeInt64(&buf, int64(len(tx.Outputs)))
	for _, out := range tx.Outputs {
		writeInt64(&buf, int64(out.Value))
		writeBytes(&buf, out.PubKeyHash)
	}

	return buf.Bytes()
}

func writeInt64(buf *bytes.Buffer, value int64) {
	var encoded [8]byte
	binary.BigEndian.PutUint64(encoded[:], uint64(value))
	buf.Write(encoded[:])
}

func writeBytes(buf *bytes.Buffer, data []byte) {
	writeInt64(buf, int64(len(data)))
	buf.Write(data)
}

func (tx *Transaction) hash() []byte {
	hash := sha256.Sum256(tx.hashableData())
	return hash[:]
}

func IsCoinbaseTX(tx *Transaction) bool {
	return len(tx.Inputs) == 1 && tx.Inputs[0].Vout == -1
}

func (bc *Blockchain) NewCoinbaseTX(to BlockchainAddress, data string) (*Transaction, error) {
	if !to.Validate() {
		return nil, fmt.Errorf("invalid coinbase address %q", to)
	}

	if data == "" {
		randData := make([]byte, 20)
		if _, err := rand.Read(randData); err != nil {
			return nil, fmt.Errorf("generate coinbase data: %w", err)
		}
		data = fmt.Sprintf("%x", randData)
	}

	publicKeyHash := to.GetPublicKeyHash()
	if publicKeyHash == nil {
		return nil, fmt.Errorf("invalid coinbase address %q", to)
	}

	txIn := TXInput{[]byte{}, -1, nil, []byte(data)}
	txOut := TXOutput{bc.options.BlockSubsidy, publicKeyHash}
	tx := Transaction{nil, []TXInput{txIn}, []TXOutput{txOut}}
	tx.ID = tx.hash()

	return &tx, nil
}

func NewUTXOTransaction(from *Wallet, to BlockchainAddress, amount int, bc *Blockchain) (*Transaction, error) {
	fromAddr := from.GetAddress()
	if !fromAddr.Validate() {
		return nil, fmt.Errorf("sender address is not valid")
	}
	if !to.Validate() {
		return nil, fmt.Errorf("recipient address is not valid")
	}

	var inputs []TXInput
	var outputs []TXOutput

	utxoSet := newUTXOSet(bc)
	publicKeyHash := from.GetAddress().GetPublicKeyHash()
	if publicKeyHash == nil {
		return nil, fmt.Errorf("sender address is not valid")
	}
	acc, spendableOutputs, err := utxoSet.findSpendableOutputs(publicKeyHash, amount)
	if err != nil {
		return nil, fmt.Errorf("find spendable outputs: %w", err)
	}

	if acc < amount {
		msg := fmt.Sprintf("balance %d of account %q is not enough to create transaction with amount %d", acc, fromAddr, amount)
		return nil, errors.New(msg)
	}

	for txIDHex, outIndices := range spendableOutputs {
		txID, err := hex.DecodeString(txIDHex)
		if err != nil {
			return nil, fmt.Errorf("decode transaction id %q: %w", txIDHex, err)
		}

		for _, outIdx := range outIndices {
			in := TXInput{txID, outIdx, nil, from.PublicKey}
			inputs = append(inputs, in)
		}
	}

	spentOutput := *NewTXOutput(amount, to)
	outputs = append(outputs, spentOutput)

	if acc > amount {
		change := acc - amount
		changeOutput := *NewTXOutput(change, fromAddr)
		outputs = append(outputs, changeOutput)
	}

	tx := Transaction{nil, inputs, outputs}
	if err := bc.signTransaction(from.PrivateKey, &tx); err != nil {
		return nil, err
	}
	tx.ID = tx.hash()

	return &tx, nil
}

func (tx *Transaction) sign(privateKey ecdsa.PrivateKey, prevTXs map[string]Transaction) error {
	if IsCoinbaseTX(tx) {
		return nil
	}

	txCopy := tx.trimmedCopy()

	for inIdx, inCopy := range txCopy.Inputs {
		prevTX, ok := prevTXs[hex.EncodeToString(inCopy.TxID)]
		if !ok {
			return fmt.Errorf("referenced transaction %x not found", inCopy.TxID)
		}
		if inCopy.Vout < 0 || inCopy.Vout >= len(prevTX.Outputs) {
			return fmt.Errorf("referenced output %x:%d not found", inCopy.TxID, inCopy.Vout)
		}

		txCopy.Inputs[inIdx].PubKey = prevTX.Outputs[inCopy.Vout].PubKeyHash
		txCopy.ID = txCopy.hash()
		txCopy.Inputs[inIdx].PubKey = nil

		r, s, err := ecdsa.Sign(rand.Reader, &privateKey, txCopy.ID)
		if err != nil {
			return fmt.Errorf("sign transaction input %d: %w", inIdx, err)
		}
		tx.Inputs[inIdx].Signature = EncodeSignature(r, s)
	}

	return nil
}

func (tx *Transaction) trimmedCopy() *Transaction {
	var inputs []TXInput
	var outputs []TXOutput

	for _, in := range tx.Inputs {
		newIn := TXInput{in.TxID, in.Vout, nil, nil}
		inputs = append(inputs, newIn)
	}

	for _, out := range tx.Outputs {
		newOut := TXOutput{out.Value, out.PubKeyHash}
		outputs = append(outputs, newOut)
	}

	txCopy := &Transaction{tx.ID, inputs, outputs}
	return txCopy
}
