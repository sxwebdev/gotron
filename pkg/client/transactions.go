package client

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"

	"github.com/decred/dcrd/dcrec/secp256k1/v4"
	"github.com/sxwebdev/gotron/internal/keys"
	"github.com/sxwebdev/gotron/pkg/tronutils"
	"github.com/sxwebdev/gotron/schema/pb/api"
	"github.com/sxwebdev/gotron/schema/pb/core"
	"google.golang.org/protobuf/proto"
)

// GetTransactionByHash returns transaction details by hash
func (c *Client) GetTransactionByHash(ctx context.Context, hash string) (*core.Transaction, error) {
	hashBytes, err := tronutils.FromHex(hash)
	if err != nil {
		return nil, fmt.Errorf("get transaction by hash error: %v", err)
	}

	tx, err := c.transport.GetTransactionById(ctx, hashBytes)
	if err != nil {
		return nil, err
	}
	if size := proto.Size(tx); size > 0 {
		return tx, nil
	}
	return nil, ErrTransactionNotFound
}

// GetTransactionInfoByHash returns transaction receipt by hash
func (c *Client) GetTransactionInfoByHash(ctx context.Context, hash string) (*core.TransactionInfo, error) {
	hashBytes, err := tronutils.FromHex(hash)
	if err != nil {
		return nil, fmt.Errorf("get transaction by hash error: %v", err)
	}

	txi, err := c.transport.GetTransactionInfoById(ctx, hashBytes)
	if err != nil {
		return nil, err
	}
	if bytes.Equal(txi.GetId(), hashBytes) {
		return txi, nil
	}
	return nil, ErrTransactionInfoNotFound
}

func (c *Client) GetTransactionExtensionByHash(ctx context.Context, hash string) (*api.TransactionExtention, *core.TransactionInfo, error) {
	// Get transaction info
	txi, err := c.GetTransactionInfoByHash(ctx, hash)
	if err != nil {
		return nil, nil, err
	}

	// get block by height
	block, err := c.GetBlockByHeight(ctx, uint64(txi.GetBlockNumber()))
	if err != nil {
		return nil, nil, err
	}

	// find transaction in block
	var tx *api.TransactionExtention
	for _, item := range block.GetTransactions() {
		if bytes.Equal(item.GetTxid(), txi.GetId()) {
			tx = item
			break
		}
	}

	if tx == nil {
		return nil, nil, fmt.Errorf("can not find tx %s in block %d", hash, txi.GetBlockNumber())
	}

	return tx, txi, nil
}

// BroadcastTransaction broadcasts a signed transaction to the network
func (c *Client) BroadcastTransaction(ctx context.Context, tx *core.Transaction) (*api.Return, error) {
	result, err := c.transport.BroadcastTransaction(ctx, tx)
	if err != nil {
		return nil, err
	}
	// Both rejection shapes carry the same diagnostic value, so they produce the
	// same typed error: a node may signal failure through Result=false, through
	// a non-SUCCESS Code, or through both.
	if !result.GetResult() || result.GetCode() != api.Return_SUCCESS {
		return result, &BroadcastError{
			Code:    result.GetCode(),
			Message: string(result.GetMessage()),
		}
	}
	return result, nil
}

// SignTransaction appends a signature without modifying the caller's key.
func (c *Client) SignTransaction(tx *core.Transaction, privateKey *secp256k1.PrivateKey) error {
	if tx == nil {
		return fmt.Errorf("empty tron tx")
	}
	rawData, err := proto.Marshal(tx.GetRawData())
	if err != nil {
		return err
	}
	hash := sha256.Sum256(rawData)

	sig, err := keys.Sign(privateKey, hash[:])
	if err != nil {
		return err
	}
	tx.Signature = append(tx.Signature, sig)
	return nil
}

// ValidatePrivateKeyRaw checks the length and scalar range without retaining the key.
func ValidatePrivateKeyRaw(privateKey []byte) error {
	key, err := keys.Parse(privateKey)
	if err != nil {
		return err
	}
	key.Zero()
	return nil
}

// AddressFromPrivateKeyRaw derives the base58 Tron address for a raw 32-byte
// secp256k1 key. The temporary scalar is wiped before return.
func AddressFromPrivateKeyRaw(privateKey []byte) (string, error) {
	priv, err := keys.Parse(privateKey)
	if err != nil {
		return "", err
	}
	defer priv.Zero()
	return tronutils.PubkeyToAddress(priv.PubKey()).String(), nil
}

// SignTransactionRaw signs using a borrowed 32-byte secp256k1 private key.
// It zeroes the temporary key. The caller should clear privateKey after use.
func (c *Client) SignTransactionRaw(tx *core.Transaction, privateKey []byte) error {
	if tx == nil {
		return fmt.Errorf("empty tron tx")
	}
	priv, err := keys.Parse(privateKey)
	if err != nil {
		return err
	}
	defer priv.Zero()

	return c.SignTransaction(tx, priv)
}
