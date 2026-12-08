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
	"log"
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

func (bc *Blockchain) NewCoinbaseTX(to string, data string) *Transaction {
	if !ValidateAddress(to) {
		log.Panicf("Invalid address for coinbase transaction: %q", to)
	}

	if data == "" {
		randData := make([]byte, 20)
		_, err := rand.Read(randData)
		if err != nil {
			log.Panic(err)
		}

		data = fmt.Sprintf("%x", randData)
	}

	publicKeyHash := GetPubKeyHashFromAddress([]byte(to))

	txIn := TXInput{[]byte{}, -1, nil, []byte(data)}
	txOut := TXOutput{bc.options.BlockSubsidy, publicKeyHash}
	tx := Transaction{nil, []TXInput{txIn}, []TXOutput{txOut}}
	tx.ID = tx.hash()

	return &tx
}

func NewUTXOTransaction(from *Wallet, to string, amount int, bc *Blockchain) (*Transaction, error) {
	fromAddr := string(from.GetAddress())
	if !ValidateAddress(fromAddr) {
		return nil, fmt.Errorf("ERROR: Sender address is not valid")
	}
	if !ValidateAddress(to) {
		return nil, fmt.Errorf("ERROR: Recipient address is not valid")
	}

	var inputs []TXInput
	var outputs []TXOutput

	utxoSet := newUTXOSet(bc)
	publicKeyHash := GetPubKeyHashFromAddress(from.GetAddress())
	acc, spendableOutputs, _ := utxoSet.findSpendableOutputs(publicKeyHash, amount)

	if acc < amount {
		msg := fmt.Sprintf("Balance %d of account '%s' is not enough to create transaction with amount %d", acc, from, amount)
		return nil, errors.New(msg)
	}

	for txIDHex, outIndices := range spendableOutputs {
		txID, _ := hex.DecodeString(txIDHex)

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
	bc.signTransaction(from.PrivateKey, &tx)
	tx.ID = tx.hash()

	return &tx, nil
}

func (tx *Transaction) sign(privateKey ecdsa.PrivateKey, prevTXs map[string]Transaction) {
	if IsCoinbaseTX(tx) {
		return
	}

	txCopy := tx.trimmedCopy()

	for inIdx, inCopy := range txCopy.Inputs {
		prevTX := prevTXs[hex.EncodeToString(inCopy.TxID)]

		txCopy.Inputs[inIdx].PubKey = prevTX.Outputs[inCopy.Vout].PubKeyHash
		txCopy.ID = txCopy.hash()
		txCopy.Inputs[inIdx].PubKey = nil

		r, s, _ := ecdsa.Sign(rand.Reader, &privateKey, txCopy.ID)
		tx.Inputs[inIdx].Signature = EncodeSignature(r, s)
	}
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
