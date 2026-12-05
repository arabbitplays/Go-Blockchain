package blockchain

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/gob"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"math/big"
)

const subsidy = 10

type Transaction struct {
	ID   []byte
	Vin  []TXInput
	Vout []TXOutput
}

func (tx *Transaction) Serialize() ([]byte, error) {
	var result bytes.Buffer
	encoder := gob.NewEncoder(&result)

	err := encoder.Encode(tx)
	if err != nil {
		return nil, fmt.Errorf("encoding transaction failed: %v", err)
	}

	return result.Bytes(), nil
}

func DeserializeTransaction(d []byte) (*Transaction, error) {
	var transaction Transaction

	decoder := gob.NewDecoder(bytes.NewReader(d))
	err := decoder.Decode(&transaction)
	if err != nil {
		return nil, fmt.Errorf("decoding transaction failed: %v", err)
	}

	return &transaction, err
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

	writeInt64(&buf, int64(len(tx.Vin)))
	for _, in := range tx.Vin {
		writeBytes(&buf, in.TxID)
		writeInt64(&buf, int64(in.Vout))
		writeBytes(&buf, in.Signature)
		writeBytes(&buf, in.PubKey)
	}

	writeInt64(&buf, int64(len(tx.Vout)))
	for _, out := range tx.Vout {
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
	return len(tx.Vin) == 1 && tx.Vin[0].Vout == -1
}

func NewCoinbaseTX(to string, data string) *Transaction {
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
	txOut := TXOutput{subsidy, publicKeyHash}
	tx := Transaction{nil, []TXInput{txIn}, []TXOutput{txOut}}
	tx.ID = tx.hash()

	return &tx
}

func NewUTXOTransaction(nodeID string, from string, to string, amount int, bc *Blockchain) (*Transaction, error) {
	if !ValidateAddress(from) {
		return nil, fmt.Errorf("ERROR: Sender address is not valid")
	}
	if !ValidateAddress(to) {
		return nil, fmt.Errorf("ERROR: Recipient address is not valid")
	}

	var inputs []TXInput
	var outputs []TXOutput

	utxoSet := NewUTXOSet(bc)
	publicKeyHash := GetPubKeyHashFromAddress([]byte(from))
	acc, spendableOutputs, _ := utxoSet.FindSpendableOutputs(publicKeyHash, amount)

	if acc < amount {
		msg := fmt.Sprintf("Balance %d of account '%s' is not enough to create transaction with amount %d", acc, from, amount)
		return nil, errors.New(msg)
	}

	walletRepo := NewWalletRepo(nodeID)
	wallet := walletRepo.GetWallet(from)

	for txIDHex, outIndices := range spendableOutputs {
		txID, _ := hex.DecodeString(txIDHex)

		for _, outIdx := range outIndices {
			in := TXInput{txID, outIdx, nil, wallet.PublicKey}
			inputs = append(inputs, in)
		}
	}

	spentOutput := *NewTXOutput(amount, to)
	outputs = append(outputs, spentOutput)

	if acc > amount {
		change := acc - amount
		changeOutput := *NewTXOutput(change, from)
		outputs = append(outputs, changeOutput)
	}

	tx := Transaction{nil, inputs, outputs}
	tx.ID = tx.hash()
	bc.SignTransaction(wallet.PrivateKey, &tx)

	return &tx, nil
}

func (tx *Transaction) sign(privateKey ecdsa.PrivateKey, prevTXs map[string]Transaction) {
	if IsCoinbaseTX(tx) {
		return
	}

	txCopy := tx.trimmedCopy()

	for inIdx, inCopy := range txCopy.Vin {
		prevTX := prevTXs[hex.EncodeToString(inCopy.TxID)]

		txCopy.Vin[inIdx].PubKey = prevTX.Vout[inCopy.Vout].PubKeyHash
		txCopy.ID = txCopy.hash()
		txCopy.Vin[inIdx].PubKey = nil

		r, s, _ := ecdsa.Sign(rand.Reader, &privateKey, txCopy.ID)
		tx.Vin[inIdx].Signature = EncodeSignature(r, s)
	}
}

func (tx *Transaction) verify(prevTXs map[string]Transaction) bool {
	if IsCoinbaseTX(tx) {
		return true
	}

	txCopy := tx.trimmedCopy()
	curve := elliptic.P256()

	for inIdx, in := range tx.Vin {
		prevTX, ok := prevTXs[hex.EncodeToString(in.TxID)]
		if !ok || in.Vout < 0 || in.Vout >= len(prevTX.Vout) {
			return false
		}
		if len(in.Signature) != 2*coordinateSize || len(in.PubKey) != 2*coordinateSize {
			return false
		}

		prevOutput := prevTX.Vout[in.Vout]
		if !in.UsesKey(prevOutput.PubKeyHash) { // check, that the input has the right public key to spend the output
			return false
		}
		txCopy.Vin[inIdx].PubKey = prevOutput.PubKeyHash
		txCopy.ID = txCopy.hash()
		txCopy.Vin[inIdx].PubKey = nil

		r := big.Int{}
		s := big.Int{}
		r.SetBytes(in.Signature[:coordinateSize])
		s.SetBytes(in.Signature[coordinateSize:])

		x := big.Int{}
		y := big.Int{}
		x.SetBytes(in.PubKey[:coordinateSize])
		y.SetBytes(in.PubKey[coordinateSize:])

		rawPubKey := ecdsa.PublicKey{Curve: curve, X: &x, Y: &y}

		if ecdsa.Verify(&rawPubKey, txCopy.ID, &r, &s) == false {
			return false
		}
	}

	return true
}

func (tx *Transaction) trimmedCopy() *Transaction {
	var inputs []TXInput
	var outputs []TXOutput

	for _, in := range tx.Vin {
		newIn := TXInput{in.TxID, in.Vout, nil, nil}
		inputs = append(inputs, newIn)
	}

	for _, out := range tx.Vout {
		newOut := TXOutput{out.Value, out.PubKeyHash}
		outputs = append(outputs, newOut)
	}

	txCopy := &Transaction{tx.ID, inputs, outputs}
	return txCopy
}
