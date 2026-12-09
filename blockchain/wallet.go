package blockchain

import (
	"fmt"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"math/big"

	"golang.org/x/crypto/ripemd160"

	"bytes"
	"crypto/x509"

	"example.com/blockchainApp/util"
)

// coordinateSize is the fixed byte length of a P-256 coordinate (and of an
// ECDSA r/s value). big.Int.Bytes() strips leading zeros, so values must be
// left-padded to this size before concatenating/splitting them.
const coordinateSize = 32

type BlockchainAddress string

// padToSize returns the big-endian bytes of v left-padded with zeros to size.
func padToSize(v *big.Int, size int) []byte {
	b := v.Bytes()
	padded := make([]byte, size)
	copy(padded[size-len(b):], b)
	return padded
}

// EncodePublicKey returns X||Y, each padded to coordinateSize bytes.
func EncodePublicKey(x, y *big.Int) []byte {
	key := make([]byte, 2*coordinateSize)
	copy(key[:coordinateSize], padToSize(x, coordinateSize))
	copy(key[coordinateSize:], padToSize(y, coordinateSize))
	return key
}

// EncodeSignature returns r||s, each padded to coordinateSize bytes.
func EncodeSignature(r, s *big.Int) []byte {
	sig := make([]byte, 2*coordinateSize)
	copy(sig[:coordinateSize], padToSize(r, coordinateSize))
	copy(sig[coordinateSize:], padToSize(s, coordinateSize))
	return sig
}

const version = byte(0x00)
const addressChecksumLen = 4

type Wallet struct {
	PrivateKey ecdsa.PrivateKey
	PublicKey  []byte
}

func NewWallet() (*Wallet, error) {
	private, public, err := newKeyPair()
	if err != nil {
		return nil, err
	}
	return &Wallet{PrivateKey: private, PublicKey: public}, nil
}

func newKeyPair() (ecdsa.PrivateKey, []byte, error) {
	curve := elliptic.P256()
	private, err := ecdsa.GenerateKey(curve, rand.Reader)
	if err != nil {
		return ecdsa.PrivateKey{}, nil, fmt.Errorf("generate key pair: %w", err)
	}
	pubKey := EncodePublicKey(private.PublicKey.X, private.PublicKey.Y)

	return *private, pubKey, nil
}

func (address BlockchainAddress) GetPublicKeyHash() []byte {
	decoded := util.Base58Decode([]byte(address))
	if len(decoded) < 1+addressChecksumLen {
		return nil
	}
	return decoded[1 : len(decoded)-addressChecksumLen]
}

func (w Wallet) GetAddress() BlockchainAddress {
	pubKeyHash := HashPubKey(w.PublicKey)

	versionedPayload := append([]byte{version}, pubKeyHash...)
	checksum := checksum(versionedPayload)

	fullPayload := append(versionedPayload, checksum...)
	address := util.Base58Encode(fullPayload)

	return BlockchainAddress(address)
}

func (address BlockchainAddress) Validate() bool {
	decoded := util.Base58Decode([]byte(address))
	if len(decoded) < 1+addressChecksumLen {
		return false
	}

	actualChecksum := decoded[len(decoded)-addressChecksumLen:]
	payload := decoded[:len(decoded)-addressChecksumLen]

	targetChecksum := checksum(payload)
	return bytes.Equal(actualChecksum, targetChecksum)
}

func HashPubKey(pubKey []byte) []byte {
	publicSHA256 := sha256.Sum256(pubKey)

	hasher := ripemd160.New()
	hasher.Write(publicSHA256[:])
	pubKeyHash := hasher.Sum(nil)

	return pubKeyHash
}

func checksum(payload []byte) []byte {
	firstSHA := sha256.Sum256(payload)
	secondSHA := sha256.Sum256(firstSHA[:])

	return secondSHA[:addressChecksumLen]
}

func (w Wallet) GobEncode() ([]byte, error) {
	keyBytes, err := x509.MarshalECPrivateKey(&w.PrivateKey)
	if err != nil {
		return nil, err
	}
	return util.GobEncode(keyBytes)
}

func (w *Wallet) GobDecode(data []byte) error {
	keyBytes, err := util.GobDecode[[]byte](data)
	if err != nil {
		return err
	}
	priv, err := x509.ParseECPrivateKey(*keyBytes)
	if err != nil {
		return err
	}
	w.PrivateKey = *priv
	w.PublicKey = EncodePublicKey(priv.PublicKey.X, priv.PublicKey.Y)
	return nil
}
