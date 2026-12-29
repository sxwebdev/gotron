// Package address provides functionality for generating and managing Tron addresses.
package address

import (
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	"github.com/sxwebdev/go-bip39"
	"github.com/sxwebdev/go-bip39/wordlists"
	"github.com/sxwebdev/gotron/internal/keys"
	"github.com/sxwebdev/gotron/pkg/tronutils"
)

const (
	// BIP44 constants
	bip44Purpose   = 44
	tronCoinType   = 195
	defaultAccount = 0
	defaultChange  = 0
)

var (
	// ErrInvalidMnemonic is returned when the mnemonic is invalid
	ErrInvalidMnemonic = errors.New("invalid mnemonic")
	// ErrInvalidPrivateKey is returned when the private key is invalid
	ErrInvalidPrivateKey = keys.ErrInvalidPrivateKey
	// ErrInvalidAddress is returned when the address is invalid
	ErrInvalidAddress = errors.New("invalid address")
)

// Address owns a secp256k1 key pair. Call PrivateKey.Zero after the last
// signature. JSON contains only the base58 address.
type Address struct {
	PrivateKey *secp256k1.PrivateKey `json:"-"`
	PublicKey  *secp256k1.PublicKey  `json:"-"`
	Address    string
	Mnemonic   string `json:"-"`
}

// The English word list is fixed and the codec is safe for concurrent use.
var englishCodec, englishCodecErr = bip39.NewCodec(wordlists.English())

// GenerateMnemonic generates a new BIP39 mnemonic phrase
// strength should be 128, 160, 192, 224, or 256 bits
func GenerateMnemonic(strength int) (string, error) {
	if strength%32 != 0 || strength < 128 || strength > 256 {
		return "", errors.New("invalid strength: must be 128, 160, 192, 224, or 256")
	}

	if englishCodecErr != nil {
		return "", englishCodecErr
	}
	entropy, err := bip39.NewEntropy(strength)
	if err != nil {
		return "", fmt.Errorf("failed to generate entropy: %w", err)
	}

	mnemonic, err := englishCodec.NewMnemonic(entropy)
	if err != nil {
		return "", fmt.Errorf("failed to generate mnemonic: %w", err)
	}

	return mnemonic, nil
}

// FromMnemonic creates an address from a BIP39 mnemonic and optional passphrase
func FromMnemonic(mnemonic, passphrase string, index uint32) (*Address, error) {
	return NewGenerator(mnemonic, passphrase).Generate(index)
}

// Generate creates a new random Tron address
func Generate() (*Address, error) {
	privateKey, err := secp256k1.GeneratePrivateKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate private key: %w", err)
	}

	return fromKey(privateKey, "")
}

// FromPrivateKey imports an address from a hex-encoded private key
func FromPrivateKey(privateKeyHex string) (*Address, error) {
	privateKey, err := keys.ParseHex(privateKeyHex)
	if err != nil {
		return nil, err
	}

	return fromKey(privateKey, "")
}

// The returned Address owns key. Its caller may zero the key after signing.
func fromKey(key *secp256k1.PrivateKey, mnemonic string) (*Address, error) {
	if key == nil || key.Key.IsZero() {
		return nil, ErrInvalidPrivateKey
	}
	pub := key.PubKey()
	return &Address{
		PrivateKey: key,
		PublicKey:  pub,
		Address:    tronutils.PubkeyToAddress(pub).String(),
		Mnemonic:   mnemonic,
	}, nil
}

// PrivateKeyHex exports the private key as hex. The resulting string cannot
// be wiped with PrivateKey.Zero. Prefer signing with the key directly.
func (a *Address) PrivateKeyHex() string {
	if a == nil || a.PrivateKey == nil || a.PrivateKey.Key.IsZero() {
		return ""
	}
	raw := a.PrivateKey.Serialize()
	defer clear(raw)
	return hex.EncodeToString(raw)
}

// PublicKeyHex returns the compressed public key as hex.
func (a *Address) PublicKeyHex() string {
	if a == nil || a.PublicKey == nil {
		return ""
	}
	return hex.EncodeToString(a.PublicKey.SerializeCompressed())
}

// Validate checks if a Tron address is valid
func Validate(address string) error {
	if _, err := tronutils.DecodeCheck(address); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidAddress, err)
	}
	return nil
}
