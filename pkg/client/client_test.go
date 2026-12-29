package client_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/sxwebdev/gotron/pkg/client"
)

func initClient(t *testing.T) *client.Client {
	t.Helper()
	// Initialize the Tron client for testing
	cfg := client.Config{
		Nodes: []client.NodeConfig{
			{
				Protocol: client.ProtocolGRPC,
				Address:  "tron-grpc.publicnode.com:443",
				UseTLS:   true,
			},
		},
	}

	c, err := client.New(cfg)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, c.Close()) })
	return c
}

func TestGetNowBlock(t *testing.T) {
	c := initClient(t)

	number, err := c.GetLastBlockHeight(t.Context())
	require.NoError(t, err)

	require.Positive(t, number)
}

func TestGetAccount(t *testing.T) {
	c := initClient(t)

	account, err := c.GetAccount(t.Context(), "TDEPJkL1dUGWvrJ4pFkFok2x2zoW3diFMh")
	require.NoError(t, err)
	require.NotNil(t, account)
}

func TestGetAccountBalance(t *testing.T) {
	c := initClient(t)

	balance, err := c.GetAccountBalance(t.Context(), "TDEPJkL1dUGWvrJ4pFkFok2x2zoW3diFMh")
	require.NoError(t, err)
	require.Greater(t, balance, client.SUN(0))
}
