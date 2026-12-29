// Package crypto provides cryptographic functions for Tron transactions.
package crypto

import (
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	dcrecdsa "github.com/decred/dcrd/dcrec/secp256k1/v4/ecdsa"
	"github.com/sxwebdev/gotron/internal/keys"
	"github.com/sxwebdev/gotron/pkg/tronutils"
)

var (
	// ErrInvalidPrivateKey is returned when the private key is invalid
	ErrInvalidPrivateKey = keys.ErrInvalidPrivateKey
	// ErrInvalidSignature is returned when the signature is invalid
	ErrInvalidSignature = errors.New("invalid signature")
)

// SignData signs data with the given private key using ECDSA
func SignData(data []byte, privateKeyHex string) ([]byte, error) {
	key, err := keys.ParseHex(privateKeyHex)
	if err != nil {
		return nil, err
	}
	defer key.Zero()
	return keys.Sign(key, HashKeccak256(data))
}

// HashSHA256 performs SHA256 hashing
func HashSHA256(data []byte) []byte {
	hash := sha256.Sum256(data)
	return hash[:]
}

// HashKeccak256 performs Keccak256 hashing
func HashKeccak256(data []byte) []byte {
	return tronutils.Keccak256(data)
}

// VerifySignature checks a canonical Tron signature including its recovery ID.
func VerifySignature(publicKey *secp256k1.PublicKey, hash, signature []byte) bool {
	if publicKey == nil {
		return false
	}
	recovered, err := RecoverPublicKey(hash, signature)
	return err == nil && recovered.IsEqual(publicKey)
}

// RecoverPublicKey converts a Tron [r | s | v] signature to compact format.
func RecoverPublicKey(hash, signature []byte) (*secp256k1.PublicKey, error) {
	if len(hash) != 32 || len(signature) != 65 || signature[64] > 1 {
		return nil, ErrInvalidSignature
	}
	var s secp256k1.ModNScalar
	if s.SetByteSlice(signature[32:64]) || s.IsOverHalfOrder() {
		return nil, ErrInvalidSignature
	}
	var compact [65]byte
	compact[0] = 27 + signature[64]
	copy(compact[1:], signature[:64])
	pub, _, err := dcrecdsa.RecoverCompact(compact[:], hash)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidSignature, err)
	}
	return pub, nil
}
