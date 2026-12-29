package gotron_test

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/sxwebdev/gotron/pkg/address"
	"github.com/sxwebdev/gotron/pkg/client"
	"github.com/sxwebdev/gotron/pkg/tronutils"
	"github.com/sxwebdev/gotron/schema/pb/core"
)

// documentedAddressAPI lists every pkg/address identifier the docs are allowed
// to reference. Each entry is a compile-time reference to the real symbol, so a
// rename in the package breaks this file, and a doc example naming something
// that is not here fails TestDocsReferenceRealAPI.
//
// This exists because the docs previously advertised address.PrivateKeyFromHex
// and address.NewAddressGenerator, neither of which was ever defined - anyone
// copying those examples got a compile error.
var documentedAddressAPI = map[string]any{
	"Address":          address.Address{},
	"FromMnemonic":     address.FromMnemonic,
	"FromPrivateKey":   address.FromPrivateKey,
	"Generate":         address.Generate,
	"GenerateMnemonic": address.GenerateMnemonic,
	"NewGenerator":     address.NewGenerator,
	"Validate":         address.Validate,
}

// documentedTronutilsAPI plays the same role for pkg/tronutils.
var documentedTronutilsAPI = map[string]any{
	"Base58ToAddress":  tronutils.Base58ToAddress,
	"Base64ToAddress":  tronutils.Base64ToAddress,
	"BigToAddress":     tronutils.BigToAddress,
	"Bytes2Hex":        tronutils.Bytes2Hex,
	"BytesToHexString": tronutils.BytesToHexString,
	"DecodeCheck":      tronutils.DecodeCheck,
	"EncodeCheck":      tronutils.EncodeCheck,
	"FromHex":          tronutils.FromHex,
	"Has0xPrefix":      tronutils.Has0xPrefix,
	"Hex2Bytes":        tronutils.Hex2Bytes,
	"HexToAddress":     tronutils.HexToAddress,
	"IsHex":            tronutils.IsHex,
	"Keccak256":        tronutils.Keccak256,
	"LeftPadBytes":     tronutils.LeftPadBytes,
	"RightPadBytes":    tronutils.RightPadBytes,
}

func TestDocsReferenceRealAPI(t *testing.T) {
	t.Parallel()

	docFiles := []string{"README.md", "doc.go"}
	for _, pattern := range []string{"docs/*.md", "skills/gotron/*.md", "skills/gotron/references/*.md"} {
		matches, err := filepath.Glob(pattern)
		require.NoError(t, err)
		require.NotEmpty(t, matches, "no documentation matches %s", pattern)
		docFiles = append(docFiles, matches...)
	}

	pkgs := []struct {
		name  string
		known map[string]any
	}{
		{"address", documentedAddressAPI},
		{"tronutils", documentedTronutilsAPI},
	}

	for _, p := range pkgs {
		t.Run(p.name, func(t *testing.T) {
			t.Parallel()

			re := regexp.MustCompile(`\b` + p.name + `\.([A-Z]\w*)`)

			for _, file := range docFiles {
				content, err := os.ReadFile(file)
				require.NoError(t, err)

				for _, m := range re.FindAllStringSubmatch(string(content), -1) {
					require.Contains(t, p.known, m[1],
						"%s references %s.%s, which is not part of the package's public API",
						file, p.name, m[1])
				}
			}
		})
	}
}

// TestDocumentedSigningFlowCompiles exercises the exact call sequence the README
// and doc.go show for signing: FromPrivateKey followed by SignTransaction on the
// returned *secp256k1.PrivateKey field.
func TestDocumentedSigningFlowCompiles(t *testing.T) {
	t.Parallel()

	generated, err := address.Generate()
	require.NoError(t, err)

	defer generated.PrivateKey.Zero()
	signer, err := address.FromPrivateKey(generated.PrivateKeyHex())
	require.NoError(t, err)
	require.NotNil(t, signer.PrivateKey)
	defer signer.PrivateKey.Zero()
	require.NoError(t, new(client.Client).SignTransaction(&core.Transaction{}, signer.PrivateKey))
	require.Equal(t, generated.Address, signer.Address)
}
