package address

import (
	"encoding/json/v2"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/sxwebdev/go-bip39"
	"github.com/sxwebdev/gotron/pkg/tronutils"
)

func TestFromPrivateKeyEdgeCases(t *testing.T) {
	t.Run("valid hex but wrong length", func(t *testing.T) {
		_, err := FromPrivateKey("abcd") // decodes to 2 bytes, not 32
		require.Error(t, err)
	})
	t.Run("zero key", func(t *testing.T) {
		_, err := FromPrivateKey(strings.Repeat("0", 64))
		require.Error(t, err)
	})
}

func TestFromKeyNil(t *testing.T) {
	_, err := fromKey(nil, "")
	require.ErrorIs(t, err, ErrInvalidPrivateKey)
}

func TestValidateMalformedAddress(t *testing.T) {
	wrongPrefix := make([]byte, tronutils.AddressLength)
	wrongPrefix[0] = 0x42
	for _, input := range []string{"", tronutils.EncodeCheck(make([]byte, 10)), tronutils.EncodeCheck(wrongPrefix), tronutils.Encode([]byte{1, 2}), tronutils.Encode(append([]byte{0x41}, make([]byte, 24)...))} {
		require.ErrorIs(t, Validate(input), ErrInvalidAddress)
	}
}

func TestFromMnemonicCodec(t *testing.T) {
	const phrase = "abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon abandon about"
	for _, passphrase := range []string{"café", "cafe\u0301"} {
		addr, err := FromMnemonic(phrase, passphrase, 0)
		require.NoError(t, err)
		require.Equal(t, "TUUg9Nxg4A1TQLUef9Y6PoivcwtVRWU9hG", addr.Address)
	}

	for _, invalid := range []string{
		strings.Replace(phrase, " ", "  ", 1),
		strings.Replace(phrase, "about", "abandon", 1),
	} {
		_, err := FromMnemonic(invalid, "", 0)
		require.ErrorIs(t, err, ErrInvalidMnemonic)
	}
	_, err := FromMnemonic(phrase, "\xff", 0)
	require.ErrorIs(t, err, bip39.ErrInvalidPassphrase)
}

func TestAddressOwnsNativeKey(t *testing.T) {
	t.Parallel()
	a, err := FromMnemonic(testMnemonic, "", 0)
	require.NoError(t, err)
	require.True(t, a.PublicKey.IsEqual(a.PrivateKey.PubKey()))
	pub := a.PublicKeyHex()
	require.Len(t, pub, 66)
	require.Len(t, a.PrivateKeyHex(), 64)
	data, err := json.Marshal(a)
	require.NoError(t, err)
	require.JSONEq(t, `{"Address":"`+a.Address+`"}`, string(data))
	a.PrivateKey.Zero()
	require.Empty(t, a.PrivateKeyHex())
	require.Equal(t, pub, a.PublicKeyHex())
}
