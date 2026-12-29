// Package keys adapts Decred's secp256k1 keys and compact signatures to Tron.
package keys

import (
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	dcrecdsa "github.com/decred/dcrd/dcrec/secp256k1/v4/ecdsa"
)

var ErrInvalidPrivateKey = errors.New("invalid private key")

// ParseHex accepts an optional 0x prefix. The caller must Zero the key.
func ParseHex(s string) (*secp256k1.PrivateKey, error) {
	s = strings.TrimPrefix(s, "0x")
	if len(s) != 64 {
		return nil, ErrInvalidPrivateKey
	}
	var raw [32]byte
	defer clear(raw[:])
	if _, err := hex.Decode(raw[:], []byte(s)); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidPrivateKey, err)
	}
	return Parse(raw[:])
}

// Parse checks the original scalar before use. PrivKeyFromBytes alone truncates
// long inputs and reduces out-of-range scalars. The caller must Zero the key.
func Parse(raw []byte) (*secp256k1.PrivateKey, error) {
	if len(raw) != secp256k1.PrivKeyBytesLen {
		return nil, fmt.Errorf("%w: expected 32 bytes, got %d", ErrInvalidPrivateKey, len(raw))
	}
	var key secp256k1.PrivateKey
	if key.Key.SetByteSlice(raw) || key.Key.IsZero() {
		key.Zero()
		return nil, fmt.Errorf("%w: key is not a scalar in [1, N-1]", ErrInvalidPrivateKey)
	}
	return &key, nil
}

// Sign converts the compact header into the trailing Tron recovery ID.
func Sign(key *secp256k1.PrivateKey, hash []byte) ([]byte, error) {
	if key == nil || key.Key.IsZero() {
		return nil, ErrInvalidPrivateKey
	}
	sig := dcrecdsa.SignCompact(key, hash, false)
	v := sig[0] - 27
	if v > 1 {
		return nil, fmt.Errorf("unsupported Tron recovery ID %d", v)
	}
	copy(sig, sig[1:])
	sig[64] = v
	return sig, nil
}
