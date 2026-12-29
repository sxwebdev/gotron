package client

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
	"testing"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	"github.com/stretchr/testify/require"
	"github.com/sxwebdev/gotron/pkg/address"
	"github.com/sxwebdev/gotron/pkg/crypto"
	"github.com/sxwebdev/gotron/pkg/tronutils"
	"github.com/sxwebdev/gotron/schema/pb/api"
	"github.com/sxwebdev/gotron/schema/pb/core"
	"google.golang.org/protobuf/proto"
)

const testHash = "abababababababababababababababababababababababababababababababab"

func TestGetTransactionByHash(t *testing.T) {
	t.Run("invalid hex", func(t *testing.T) {
		c := newTestClient(&fakeTransport{})
		_, err := c.GetTransactionByHash(t.Context(), "zz")
		require.Error(t, err)
	})

	t.Run("not found (empty tx)", func(t *testing.T) {
		c := newTestClient(&fakeTransport{
			getTransactionById: func(context.Context, []byte) (*core.Transaction, error) { return nil, nil },
		})
		_, err := c.GetTransactionByHash(t.Context(), testHash)
		require.ErrorIs(t, err, ErrTransactionNotFound)
	})

	t.Run("found", func(t *testing.T) {
		c := newTestClient(&fakeTransport{
			getTransactionById: func(context.Context, []byte) (*core.Transaction, error) {
				return &core.Transaction{RawData: &core.TransactionRaw{RefBlockBytes: []byte{0x01}}}, nil
			},
		})
		tx, err := c.GetTransactionByHash(t.Context(), testHash)
		require.NoError(t, err)
		require.NotNil(t, tx)
	})
}

func TestGetTransactionInfoByHash(t *testing.T) {
	// Regression: a nil info response must not panic on txi.Id.
	t.Run("nil response does not panic", func(t *testing.T) {
		c := newTestClient(&fakeTransport{
			getTransactionInfoById: func(context.Context, []byte) (*core.TransactionInfo, error) { return nil, nil },
		})
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("panicked on nil info: %v", r)
			}
		}()
		_, err := c.GetTransactionInfoByHash(t.Context(), testHash)
		require.ErrorIs(t, err, ErrTransactionInfoNotFound)
	})

	t.Run("id mismatch", func(t *testing.T) {
		c := newTestClient(&fakeTransport{
			getTransactionInfoById: func(context.Context, []byte) (*core.TransactionInfo, error) {
				return &core.TransactionInfo{Id: []byte{0x99}}, nil
			},
		})
		_, err := c.GetTransactionInfoByHash(t.Context(), testHash)
		require.ErrorIs(t, err, ErrTransactionInfoNotFound)
	})

	t.Run("found", func(t *testing.T) {
		c := newTestClient(&fakeTransport{
			getTransactionInfoById: func(_ context.Context, id []byte) (*core.TransactionInfo, error) {
				return &core.TransactionInfo{Id: id}, nil
			},
		})
		txi, err := c.GetTransactionInfoByHash(t.Context(), testHash)
		require.NoError(t, err)
		require.NotNil(t, txi)
	})
}

func TestBroadcastTransaction(t *testing.T) {
	t.Run("result false", func(t *testing.T) {
		c := newTestClient(&fakeTransport{
			broadcastTransaction: func(context.Context, *core.Transaction) (*api.Return, error) {
				return &api.Return{Result: false, Message: []byte("rejected")}, nil
			},
		})
		_, err := c.BroadcastTransaction(t.Context(), &core.Transaction{})
		require.ErrorContains(t, err, "rejected")
	})

	t.Run("non-success code", func(t *testing.T) {
		c := newTestClient(&fakeTransport{
			broadcastTransaction: func(context.Context, *core.Transaction) (*api.Return, error) {
				return &api.Return{Result: true, Code: api.Return_TAPOS_ERROR, Message: []byte("tapos")}, nil
			},
		})
		_, err := c.BroadcastTransaction(t.Context(), &core.Transaction{})
		require.ErrorContains(t, err, "tapos")
	})

	t.Run("success", func(t *testing.T) {
		c := newTestClient(&fakeTransport{
			broadcastTransaction: func(context.Context, *core.Transaction) (*api.Return, error) {
				return &api.Return{Result: true, Code: api.Return_SUCCESS}, nil
			},
		})
		res, err := c.BroadcastTransaction(t.Context(), &core.Transaction{})
		require.NoError(t, err)
		require.True(t, res.GetResult())
	})
}

func TestSignTransaction(t *testing.T) {
	c := &Client{}

	t.Run("nil tx", func(t *testing.T) {
		require.Error(t, c.SignTransaction(nil, nil))
	})

	t.Run("invalid keys leave the transaction unchanged", func(t *testing.T) {
		tx := &core.Transaction{Signature: [][]byte{{42}}}
		for _, key := range []*secp256k1.PrivateKey{nil, {}} {
			require.ErrorIs(t, c.SignTransaction(tx, key), ErrInvalidPrivateKey)
			require.Equal(t, [][]byte{{42}}, tx.Signature)
		}
	})

	t.Run("appends signature", func(t *testing.T) {
		account, err := address.FromPrivateKey(strings.Repeat("0", 63) + "1")
		require.NoError(t, err)
		tx := &core.Transaction{RawData: &core.TransactionRaw{RefBlockBytes: []byte{0x01}}}
		require.NoError(t, c.SignTransaction(tx, account.PrivateKey))
		require.Len(t, tx.Signature, 1)
		require.Len(t, tx.Signature[0], 65)
		require.NoError(t, c.SignTransaction(tx, account.PrivateKey))
		require.Equal(t, tx.Signature[0], tx.Signature[1])
		account.PrivateKey.Zero()
		require.ErrorIs(t, c.SignTransaction(tx, account.PrivateKey), ErrInvalidPrivateKey)
		require.Len(t, tx.Signature, 2)
	})
}

// signingKeys spans the whole valid scalar range, because the reordering of the
// compact signature and the mod-N handling are exactly what a mid-range key
// would not exercise.
var signingKeys = []struct {
	name      string
	hex       string
	signature string
}{
	{"smallest valid scalar", strings.Repeat("0", 63) + "1", "c6f52d6d185fee48f044e2d266cc3c3ebcadd4cd66a42780f91a6d9b94c1b0e31406b8df543fb237f2b7ed7de161a0c4c50396b5923bdbc8bf9c8513e8f02e9300"},
	{"arbitrary key", "4c0883a69102937d6231471b5dbb6204fe5129617082792ae468d01a3f362318", "348be5c4f545ef3c637b60f64ba17bed3f28f7e70b6327ac84459e33241d2aab49827333d2c93c12a16d0099a84d8c44b1175b0df8c5fc5f3be0513608b7a91801"},
	{"largest valid scalar", "fffffffffffffffffffffffffffffffebaaedce6af48a03bbfd25e8cd036413f", "da83134702d98e0139897c9795845497afbbdbf7c2c4f5af1d8197ca5a849bff1f1180e371bbb54d0fbb198e2f537ec413690896325899a525552e935862e5d200"},
}

func TestSignTransactionRawMatchesSignTransaction(t *testing.T) {
	c := &Client{}

	for _, k := range signingKeys {
		t.Run(k.name, func(t *testing.T) {
			t.Parallel()

			raw, err := hex.DecodeString(k.hex)
			require.NoError(t, err)
			account, err := address.FromPrivateKey(k.hex)
			require.NoError(t, err)

			// Compare both entry points with signatures from the previous implementation.
			want := &core.Transaction{RawData: &core.TransactionRaw{RefBlockBytes: []byte{0x01}, Expiration: 42}}
			got := &core.Transaction{RawData: &core.TransactionRaw{RefBlockBytes: []byte{0x01}, Expiration: 42}}
			require.NoError(t, c.SignTransaction(want, account.PrivateKey))
			require.NoError(t, c.SignTransactionRaw(got, raw))
			require.Equal(t, want.GetSignature(), got.GetSignature())
			require.Equal(t, k.signature, hex.EncodeToString(got.Signature[0]))
		})
	}
}

func TestSignTransactionRawRecoversSignerKey(t *testing.T) {
	c := &Client{}

	for _, k := range signingKeys {
		t.Run(k.name, func(t *testing.T) {
			t.Parallel()

			raw, err := hex.DecodeString(k.hex)
			require.NoError(t, err)
			account, err := address.FromPrivateKey(k.hex)
			require.NoError(t, err)

			tx := &core.Transaction{RawData: &core.TransactionRaw{RefBlockBytes: []byte{0x07}}}
			require.NoError(t, c.SignTransactionRaw(tx, raw))
			require.Len(t, tx.GetSignature(), 1)
			require.Len(t, tx.GetSignature()[0], 65)

			// Recovery is independent of how the signature was produced, so it
			// catches a misplaced recovery id that a comparison against
			// SignTransaction alone would not.
			rawData, err := proto.Marshal(tx.GetRawData())
			require.NoError(t, err)
			hash := sha256.Sum256(rawData)
			pub, err := crypto.RecoverPublicKey(hash[:], tx.GetSignature()[0])
			require.NoError(t, err)
			require.Equal(t, account.Address, tronutils.PubkeyToAddress(pub).String())
		})
	}
}

func TestSignTransactionRawKeepsCallerKeyIntact(t *testing.T) {
	c := &Client{}

	raw, err := hex.DecodeString(signingKeys[1].hex)
	require.NoError(t, err)
	before := slices.Clone(raw)

	tx := &core.Transaction{RawData: &core.TransactionRaw{RefBlockBytes: []byte{0x01}}}
	require.NoError(t, c.SignTransactionRaw(tx, raw))

	// The key belongs to the caller, who has to be able to wipe it afterwards
	// (and may reuse it for a second signature in between).
	require.Equal(t, before, raw)

	require.NoError(t, c.SignTransactionRaw(tx, raw))
	require.Len(t, tx.GetSignature(), 2)
	require.Equal(t, tx.GetSignature()[0], tx.GetSignature()[1])
}

func TestSignTransactionRawRejects(t *testing.T) {
	c := &Client{}

	valid, err := hex.DecodeString(signingKeys[1].hex)
	require.NoError(t, err)

	// curveOrder is N: the first scalar that is out of range.
	curveOrder, err := hex.DecodeString("fffffffffffffffffffffffffffffffebaaedce6af48a03bbfd25e8cd0364141")
	require.NoError(t, err)

	tests := []struct {
		name    string
		tx      *core.Transaction
		key     []byte
		wantErr error
	}{
		{name: "nil tx", tx: nil, key: valid},
		{name: "nil key", tx: &core.Transaction{}, key: nil, wantErr: ErrInvalidPrivateKey},
		{name: "empty key", tx: &core.Transaction{}, key: []byte{}, wantErr: ErrInvalidPrivateKey},
		{name: "short key", tx: &core.Transaction{}, key: valid[:31], wantErr: ErrInvalidPrivateKey},
		// A 33-byte key must not sign with its first 32 bytes: SetByteSlice
		// would have truncated it to those and accepted it silently.
		{name: "long key", tx: &core.Transaction{}, key: append([]byte{0x01}, valid...), wantErr: ErrInvalidPrivateKey},
		{name: "zero key", tx: &core.Transaction{}, key: make([]byte, 32), wantErr: ErrInvalidPrivateKey},
		{name: "key equal to the curve order", tx: &core.Transaction{}, key: curveOrder, wantErr: ErrInvalidPrivateKey},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := c.SignTransactionRaw(tt.tx, tt.key)
			require.Error(t, err)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			}
			if tt.tx != nil {
				require.Empty(t, tt.tx.GetSignature())
			}
		})
	}
}

func TestValidatePrivateKeyRaw(t *testing.T) {
	valid, err := hex.DecodeString(signingKeys[1].hex)
	require.NoError(t, err)
	require.NoError(t, ValidatePrivateKeyRaw(valid))

	// The validator must not consume or alter what it inspects: callers keep
	// signing with the same slice afterwards.
	before := slices.Clone(valid)
	require.NoError(t, ValidatePrivateKeyRaw(valid))
	require.Equal(t, before, valid)

	require.ErrorIs(t, ValidatePrivateKeyRaw(nil), ErrInvalidPrivateKey)
	require.ErrorIs(t, ValidatePrivateKeyRaw(make([]byte, 32)), ErrInvalidPrivateKey)
}

func TestAddressFromPrivateKeyRaw(t *testing.T) {
	t.Parallel()

	generated, err := address.Generate()
	require.NoError(t, err)
	raw := generated.PrivateKey.Serialize()
	defer clear(raw)
	wantRaw := slices.Clone(raw)

	got, err := AddressFromPrivateKeyRaw(raw)
	require.NoError(t, err)
	require.Equal(t, generated.Address, got)
	require.Equal(t, wantRaw, raw, "caller-owned key must not be mutated")
}

func TestAddressFromPrivateKeyRawRejectsInvalidKeys(t *testing.T) {
	t.Parallel()

	for _, key := range [][]byte{nil, make([]byte, 31), make([]byte, 32)} {
		_, err := AddressFromPrivateKeyRaw(key)
		require.ErrorIs(t, err, ErrInvalidPrivateKey)
	}
}
