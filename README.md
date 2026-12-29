# Gotron SDK

[![Go Reference](https://pkg.go.dev/badge/github.com/sxwebdev/gotron.svg)](https://pkg.go.dev/github.com/sxwebdev/gotron)
[![Go Version](https://img.shields.io/badge/go-1.27-blue)](https://go.dev/)
[![License](https://img.shields.io/github/license/sxwebdev/gotron)](LICENSE)

A comprehensive Go SDK for the Tron blockchain. This library provides a complete client implementation for interacting with Tron nodes via gRPC or HTTP, managing addresses, creating and signing transactions, and working with TRC20 tokens.

## Features

- **Dual Transport Support** - gRPC and HTTP REST API
- **Round-Robin Load Balancing** - Automatic load balancing across multiple nodes
- **Tier-Based Fallback** - Primary/fallback node groups with automatic failover
- **Health Checking** - Background probes with auto-recovery before traffic resumes
- **Complete API Client** - Full implementation of Tron Wallet API
- **Address Management** - BIP39/BIP44 mnemonic support, address generation and validation
- **Transaction Handling** - Create, sign, and broadcast transactions
- **TRC20 Token Support** - Transfer, approve, balance queries, token info
- **Smart Contracts** - Deploy with constructor arguments, call, and read contract state
- **Resource Management** - Delegate/undelegate bandwidth and energy
- **Staking 2.0** - Stake/unstake TRX, withdraw unstaked funds, aggregated stake overview
- **Voting & Rewards** - Vote for super representatives, claim voting rewards
- **Account Operations** - Balance queries, account info, activation
- **Account Permissions** - Build permission updates, validate active signers, select permission IDs
- **Block & Transaction Queries** - Get blocks, transactions, and receipts
- **Multi-Network Support** - Mainnet, Shasta testnet, Nile testnet
- **Precision Arithmetic** - Uses `decimal.Decimal` for accurate calculations
- **Type Safety** - Full type definitions with validation
- **Native Implementation** - Built on official Tron protocol buffers

## AI Agent Skills

This repository includes [AI agent skills](https://github.com/sxwebdev/skills) with documentation and usage examples for all packages. Install them with the [skills](https://github.com/sxwebdev/skills) CLI:

```bash
go install github.com/sxwebdev/skills/cmd/skills@latest
skills repo add sxwebdev/gotron
```

## Installation

Go 1.27 or later is required. If you already use a pseudo-version, read the
[wallet recovery notes](CHANGELOG.md#v010) before upgrading.

```bash
go get github.com/sxwebdev/gotron@latest
```

## Quick Start

### Initialize Client

```go
package main

import (
  "context"
  "fmt"
  "log"

  "github.com/sxwebdev/gotron/pkg/client"
)

func main() {
  // Create client with gRPC node
  cfg := client.Config{
    Nodes: []client.NodeConfig{
      {
        Protocol: client.ProtocolGRPC,
        Address:  "grpc.trongrid.io:50051",
        UseTLS:   true,
      },
    },
  }

  tron, err := client.New(cfg)
  if err != nil {
    log.Fatal(err)
  }
  defer tron.Close()

  ctx := context.Background()

  // Get account balance (in TRX)
  balance, err := tron.GetAccountBalance(ctx, "TYourAddress")
  if err != nil {
    log.Fatal(err)
  }
  fmt.Printf("Balance: %s\n", balance) // e.g. "1.5 TRX"
}
```

### Generate Addresses

**Restoring an existing wallet with go-bip39 v1.0.0**

`FromMnemonic` and `Generator.Generate` now apply Unicode NFKD normalization to
the mnemonic and passphrase. Older versions used the original bytes, so a
passphrase such as `café` can now select a different wallet. Passphrase spaces
still matter. Mnemonic words must have a single space between them after
normalization. Leading, trailing and repeated spaces are rejected.

Before upgrading, verify the derived address against a known address at the
same index. If it differs, use the original software and inputs to recover
the existing wallet.

```go
import "github.com/sxwebdev/gotron/pkg/address"

// Generate a new 12-word mnemonic
mnemonic, err := address.GenerateMnemonic(128)
if err != nil {
  log.Fatal(err)
}

// Derive address from mnemonic (BIP44 path: m/44'/195'/0'/0/0)
addr, err := address.FromMnemonic(mnemonic, "", 0)
if err != nil {
  log.Fatal(err)
}

fmt.Printf("Address: %s\n", addr.Address)

// Generate random address
randomAddr, err := address.Generate()
if err != nil {
  log.Fatal(err)
}

// Import from private key
importedAddr, err := address.FromPrivateKey("your-hex-private-key")
if err != nil {
  log.Fatal(err)
}
```

### Transfer TRX

```go
import (
  "context"
  "github.com/shopspring/decimal"
  "github.com/sxwebdev/gotron/pkg/address"
)

ctx := context.Background()

// Create transfer transaction (amount in TRX)
// Every TRX amount is a SUN, so the unit is part of the signature.
// FromTRX rejects amounts that cannot be represented exactly.
amount, err := gotron.FromTRX(decimal.NewFromFloat(1.5)) // 1.5 TRX
if err != nil {
  log.Fatal(err)
}

tx, err := tron.CreateTransferTransaction(ctx, "TFromAddress", "TToAddress", amount)
if err != nil {
  log.Fatal(err)
}

// Import private key
signer, err := address.FromPrivateKey("your-hex-private-key")
if err != nil {
  log.Fatal(err)
}

// Sign transaction
defer signer.PrivateKey.Zero()
err = tron.SignTransaction(tx.Transaction, signer.PrivateKey)
if err != nil {
  log.Fatal(err)
}

// Broadcast transaction
result, err := tron.BroadcastTransaction(ctx, tx.Transaction)
if err != nil {
  log.Fatal(err)
}

fmt.Printf("Transaction broadcasted: %s\n", result.Message)
```

### TRC20 Token Operations

```go
const (
  usdtContract = "TR7NHqjeKQxGTCi8q8ZY4pL8otSzgjLj6t" // USDT on Tron
)

ctx := context.Background()

// Get token info
name, _ := tron.TRC20GetName(ctx, usdtContract)
symbol, _ := tron.TRC20GetSymbol(ctx, usdtContract)
decimals, _ := tron.TRC20GetDecimals(ctx, usdtContract)

fmt.Printf("Token: %s (%s), Decimals: %d\n", name, symbol, decimals)

// Get token balance
balance, err := tron.TRC20ContractBalance(ctx, "TYourAddress", usdtContract)
if err != nil {
    log.Fatal(err)
}
// TokenAmount prints raw minimal units; render it with the token's decimals.
fmt.Printf("Balance: %s USDT\n", balance.Decimal(6))

// Transfer tokens.
// TRC20 amounts live on the token's own scale, so they are a different type.
usdtAmount, err := gotron.FromTokenDecimal(decimal.NewFromInt(1), 6) // 1 USDT
if err != nil {
  log.Fatal(err)
}

tx, err := tron.TRC20Send(
  ctx,
  "TFromAddress",
  "TToAddress",
  usdtContract,
  usdtAmount,                  // TokenAmount, in the token's minimal units
  gotron.SUN(100_000_000),     // Fee limit: 100 TRX
)
if err != nil {
    log.Fatal(err)
}

// Sign and broadcast...
signer, err := address.FromPrivateKey("your-hex-private-key")
if err != nil { log.Fatal(err) }
defer signer.PrivateKey.Zero()
if err := tron.SignTransaction(tx.Transaction, signer.PrivateKey); err != nil { log.Fatal(err) }
result, _ := tron.BroadcastTransaction(ctx, tx.Transaction)
```

### Delegate & Reclaim Resources

```go
import "github.com/sxwebdev/gotron"

ctx := context.Background()

// Delegate 1000 TRX worth of energy to another address
tx, err := tron.DelegateResource(
  ctx,
  "TOwnerAddress",
  "TReceiverAddress",
  gotron.Energy,              // Resource type
  gotron.SUN(1000_000_000),   // 1000 TRX
  false,                      // Lock
  0,                          // Lock period
)
if err != nil {
    log.Fatal(err)
}

// Sign and broadcast...

// Reclaim delegated resources
reclaimTx, err := tron.ReclaimResource(
  ctx,
  "TOwnerAddress",
  "TReceiverAddress",
  gotron.Energy,
  gotron.SUN(1000_000_000), // 1000 TRX
)
```

### Use a Restricted Active Key

An active key can authorize a transaction owned by another account. Set the
permission id before signing; resources and balances are charged to the
transaction's owner account, not to the active key address. Signing with one key
under an active permission costs no extra fee; a transaction that ends up
carrying more than one signature burns a flat `getMultiSignFee` (1 TRX on
mainnet), which java-tron charges on the signature count and not on the
permission id. The estimators cannot see how many keys will sign, so add that
1 TRX yourself whenever you multi-sign.

```go
import (
  "github.com/sxwebdev/gotron"
  "github.com/sxwebdev/gotron/pkg/client"
  "github.com/sxwebdev/gotron/schema/pb/core"
)

err := tron.ValidatePermissionSigner(
  ctx,
  "TSourceAccount",
  "TActiveSigner",
  3,
  core.Transaction_Contract_DelegateResourceContract,
  core.Transaction_Contract_UnDelegateResourceContract,
)
if err != nil {
  log.Fatal(err)
}

tx, err := tron.DelegateResource(
  ctx,
  "TSourceAccount",
  "TReceiverAddress",
  client.ResourceTypeEnergy,
  gotron.FromTRX(1),
  false,
  0,
)
if err != nil {
  log.Fatal(err)
}
if err := client.SetPermissionID(tx, 3); err != nil {
  log.Fatal(err)
}
// Sign tx.Transaction with TActiveSigner's private key, then broadcast.
```

Use `ContractOperations`, `NewOwnerPermission`, `NewWitnessPermission`, `NewActivePermission`, and
`UpdateAccountPermissions` to build an unsigned complete-set permission update.
That update replaces every permission atomically, so preserve all existing
owner, witness, and active permissions that must remain. An operations bitmap
can allow `TriggerSmartContract`, but cannot limit it to one contract or method.
`SetPermissionID` also refreshes `TransactionExtention.Txid`; pass the complete
unsigned extension, not only its embedded transaction. It rejects transactions
that already contain signatures. Legacy accounts whose permission fields are
absent still expose java-tron's implicit owner permission `0`. The node enforces
the current dynamic `getTotalSignNum` limit on keys per permission.

Broadcasting that update burns `getUpdateAccountPermissionFee`, **100 TRX on
mainnet**, charged whether or not the permissions actually changed. It is by far
the largest fee this SDK can trigger, so fund and review the update before
signing it.

### Stake & Unstake (Stake 2.0)

All TRX amounts are `gotron.SUN`; build one from TRX with `gotron.FromTRX`.

```go
import "github.com/sxwebdev/gotron"

ctx := context.Background()

// Stake 1000 TRX for energy
tx, err := tron.Stake(ctx, "TOwnerAddress", gotron.Energy, gotron.SUN(1000_000_000))
if err != nil {
    log.Fatal(err)
}

// Sign and broadcast...

// Start unstaking. The TRX becomes withdrawable after the network's
// unfreeze delay (14 days on mainnet).
unstakeTx, err := tron.Unstake(ctx, "TOwnerAddress", gotron.Energy, gotron.SUN(1000_000_000))

// Withdraw everything whose unfreeze period has expired
withdrawTx, err := tron.WithdrawUnstaked(ctx, "TOwnerAddress")

// Cancel all pending unstakes and re-stake the TRX
cancelTx, err := tron.CancelAllUnstakes(ctx, "TOwnerAddress")
```

Aggregated view of an account's position:

```go
info, err := tron.GetStakeInfo(ctx, "TAddress")
if err != nil {
    log.Fatal(err)
}

fmt.Printf("staked: %d SUN (bandwidth %d, energy %d)\n",
    info.TotalStaked, info.StakedBandwidth, info.StakedEnergy)
fmt.Printf("unstaking: %d SUN, withdrawable now: %d SUN\n",
    info.UnstakingTotal, info.WithdrawableNow)

for _, p := range info.PendingUnstakes {
    fmt.Printf("  %s %d SUN available at %s\n", p.Resource, p.Amount, p.ExpireTime)
}

// How many more Unstake calls the account may make (max 32)
count, err := tron.GetAvailableUnstakeCount(ctx, "TAddress")

// The node's own answer for the withdrawable amount
amount, err := tron.GetWithdrawableUnstaked(ctx, "TAddress")
```

### Vote & Claim Rewards

```go
ctx := context.Background()

// Replace the entire vote set. Counts are in TRON POWER (1 per staked TRX).
tx, err := tron.VoteWitnesses(ctx, "TOwnerAddress", []client.Vote{
    {WitnessAddress: "TWitnessAddress1", Count: 100},
    {WitnessAddress: "TWitnessAddress2", Count: 50},
})

// Sign and broadcast...

// Claim accumulated voting rewards (once every 24 hours)
claimTx, err := tron.ClaimRewards(ctx, "TOwnerAddress")

// Read-only queries
reward, err := tron.GetUnclaimedReward(ctx, "TAddress")        // SUN
brokerage, err := tron.GetWitnessBrokerage(ctx, "TWitness")    // percent, 0-100
witnesses, err := tron.ListWitnesses(ctx)
```

### Deploy and Call Smart Contracts

```go
import (
    "github.com/sxwebdev/gotron/pkg/client"
    "github.com/sxwebdev/gotron/pkg/client/abi"
)

ctx := context.Background()

// solc's ABI array, or Tron's {"entrys":[...]} envelope as returned by GetContractABI
contractABI, err := abi.LoadContractABI(abiJSON)
if err != nil {
    log.Fatal(err)
}

req := client.DeployContractRequest{
    From:     "TSenderAddress",
    Name:     "MyToken",
    ABI:      contractABI,
    Bytecode: "608060405234801561001057600080fd5b50...", // solc output, 0x optional

    // Constructor arguments go here, NOT appended to Bytecode: Tron has no
    // field for them, so they are ABI-encoded and appended for you.
    ConstructorParams: `[{"uint256":"1000000"},{"address":"TOwnerAddress"}]`,

    FeeLimit:                   client.MustFromTRX(decimal.NewFromInt(1000)),
    ConsumeUserResourcePercent: 100,      // share of each call paid by the caller
    OriginEnergyLimit:          10000000, // required, must be > 0
}

// Price it before committing: a deployment whose fee limit is too low is still
// mined and charged for, and only the receipt says OUT_OF_ENERGY.
estimate, err := tron.EstimateDeployContract(ctx, req)
if err != nil {
    log.Fatal(err) // a constructor that reverts fails here, before it costs anything
}
fmt.Printf("deployment needs %s energy and %s bandwidth, costing %s\n",
    estimate.Usage.Energy, estimate.Usage.Bandwidth, estimate.Fee)

tx, err := tron.DeployContract(ctx, req)
if err != nil {
    log.Fatal(err)
}

// The address is fixed the moment the transaction is built - no need to wait
// for the receipt. Read it after the last raw_data edit: the fee limit lives in
// raw_data and changes the txID the address is derived from.
contractAddress, err := client.DeployedContractAddress(tx.GetTransaction())

if err := tron.SignTransaction(tx.GetTransaction(), privateKey); err != nil {
    log.Fatal(err)
}
if _, err := tron.BroadcastTransaction(ctx, tx.GetTransaction()); err != nil {
    log.Fatal(err)
}

// Calling a deployed contract
tx, err = tron.TriggerContract(ctx, "TSenderAddress", contractAddress,
    "transfer(address,uint256)",
    `[{"address":"TRecipient"},{"uint256":"1000000"}]`,
    client.MustFromTRX(decimal.NewFromInt(100)), // fee limit
    0, "", 0)                                    // call value, TRC10 id, TRC10 amount

// Read-only call: nothing is broadcast, the answer is in GetConstantResult()
res, err := tron.TriggerConstantContractCustom(ctx, "TSenderAddress", contractAddress,
    "balanceOf(address)", `[{"address":"TRecipient"}]`)
if errors.Is(err, client.ErrContractCallFailed) {
    // The VM refused the call - usually a revert. res is still returned, so the
    // energy burned before it gave up remains readable.
}
```

### Query Blocks and Transactions

```go
ctx := context.Background()

// Get latest block
block, err := tron.GetLastBlock(ctx)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Latest block: %d\n", block.BlockHeader.RawData.Number)

// Get block by height
specificBlock, err := tron.GetBlockByHeight(ctx, 12345678)

// Get transaction by hash
tx, err := tron.GetTransactionByHash(ctx, "transaction-hash")

// Get transaction receipt
receipt, err := tron.GetTransactionInfoByHash(ctx, "transaction-hash")
fmt.Printf("Result: %s\n", receipt.Result)
```

### Account Operations

```go
ctx := context.Background()

// Check if account is activated
isActivated, err := tron.IsAccountActivated(ctx, "TAddress")

// Estimate activation cost
estimate, err := tron.EstimateActivateAccount(ctx, "TFromAddress", "TToAddress")
fmt.Printf("Activation cost: %s\n", estimate.Fee) // e.g. "1.1 TRX"

// Get account resources
resources, err := tron.TotalAvailableResources(ctx, "TAddress")
fmt.Printf("Energy: %s, Bandwidth: %s\n",
  resources.Energy.String(),
  resources.Bandwidth.String(),
)
```

## Configuration

The SDK uses a unified `Nodes` configuration with round-robin load balancing.

### Single gRPC Node

```go
import "github.com/sxwebdev/gotron/pkg/client"

cfg := client.Config{
    Nodes: []client.NodeConfig{
        {
            Protocol: client.ProtocolGRPC,
            Address:  "grpc.trongrid.io:50051",
            UseTLS:   true,
        },
    },
}

tron, err := client.New(cfg)
```

### Single HTTP Node

```go
import "github.com/sxwebdev/gotron/pkg/client"

cfg := client.Config{
    Nodes: []client.NodeConfig{
        {
            Protocol: client.ProtocolHTTP,
            Address:  "https://api.trongrid.io",
            Headers: map[string]string{
                "TRON-PRO-API-KEY": "your-api-key",
            },
        },
    },
}

tron, err := client.New(cfg)
```

### Multiple Nodes (Round-Robin)

```go
import "github.com/sxwebdev/gotron/pkg/client"

cfg := client.Config{
    Nodes: []client.NodeConfig{
        {
            Protocol: client.ProtocolGRPC,
            Address:  "grpc.trongrid.io:50051",
            UseTLS:   true,
        },
        {
            Protocol: client.ProtocolHTTP,
            Address:  "https://api.trongrid.io",
            Headers: map[string]string{
                "TRON-PRO-API-KEY": "your-api-key",
            },
        },
        {
            Protocol: client.ProtocolHTTP,
            Address:  "https://tron-rpc.publicnode.com",
        },
    },
}

tron, err := client.New(cfg)
```

Each request uses the next node in round-robin fashion. By default a background
health-checker probes every node and excludes unhealthy ones from selection;
failed live requests count toward the per-node failure threshold. The error of
a failed call is still returned to the caller — there is no automatic retry on
the same request, the next request just goes to the next healthy node.

### Tier-based Fallback (Primary + Fallback Groups)

Nodes can be partitioned into priority tiers via `NodeConfig.Tier`
(`0` = primary, `1` = fallback, `2+` = next). Requests are routed to the
lowest-numbered tier that still has at least one healthy node; a higher tier
is only used when every node of every lower tier is unhealthy. As soon as one
primary recovers, traffic returns to it.

```go
import (
    "time"
    "github.com/sxwebdev/gotron/pkg/client"
)

cfg := client.Config{
    Nodes: []client.NodeConfig{
        // Primary group (Tier defaults to 0 if omitted)
        {Protocol: client.ProtocolGRPC, Address: "grpc.trongrid.io:50051", UseTLS: true, Tier: 0},
        {Protocol: client.ProtocolHTTP, Address: "https://api.trongrid.io",  Tier: 0},
        // Fallback group — only used when every primary is unhealthy
        {Protocol: client.ProtocolHTTP, Address: "https://tron-rpc.publicnode.com", Tier: 1},
    },
    Health: client.HealthConfig{
        FailureThreshold:     2,
        SuccessThreshold:     2,
        HealthyInterval:      30 * time.Second, // active tier
        UnhealthyInterval:    5 * time.Second,  // any unhealthy node
        InactiveTierInterval: 5 * time.Minute,  // healthy fallbacks (rate-limit/billing friendly)
        ProbeTimeout:         5 * time.Second,
    },
}

tron, err := client.New(cfg)
```

When every node of every tier is unhealthy, calls return `client.ErrNoHealthyNodes` —
detect with `errors.Is(err, client.ErrNoHealthyNodes)`. The health-checker keeps
probing all nodes and they re-enter the pool the moment they recover.

### Disabling Health Checks

To restore the legacy plain round-robin behaviour (no health-checker, no tiers,
errors returned as-is):

```go
cfg := client.Config{
    Nodes:  nodes,
    Health: client.HealthConfig{Disabled: true},
}
```

### TronGrid with API Key (gRPC)

The `Headers` field works for both HTTP and gRPC transports:

```go
import "github.com/sxwebdev/gotron/pkg/client"

cfg := client.Config{
    Nodes: []client.NodeConfig{
        {
            Protocol: client.ProtocolGRPC,
            Address:  "grpc.trongrid.io:50051",
            UseTLS:   true,
            Headers: map[string]string{
                "TRON-PRO-API-KEY": "your-api-key",
            },
        },
    },
}

tron, err := client.New(cfg)
```

### Custom HTTP Client

```go
import (
    "net/http"
    "time"
    "github.com/sxwebdev/gotron/pkg/client"
)

cfg := client.Config{
    Nodes: []client.NodeConfig{
        {
            Protocol: client.ProtocolHTTP,
            Address:  "https://your-custom-node",
            HTTPClient: &http.Client{
                Timeout: 60 * time.Second,
            },
            Headers: map[string]string{
                "Authorization": "Bearer your-token",
            },
        },
    },
}

tron, err := client.New(cfg)
```

## Prometheus Metrics

The SDK supports optional metrics for monitoring RPC performance. You can use the built-in Prometheus metrics or provide a custom `MetricsCollector` implementation.

### Built-in Prometheus Metrics

```go
import (
    "github.com/prometheus/client_golang/prometheus"
    "github.com/sxwebdev/gotron/pkg/client"
)

// Create built-in metrics collector
metrics := client.NewMetrics(prometheus.DefaultRegisterer)

// Create client with metrics
cfg := client.Config{
    Nodes: []client.NodeConfig{
        {
            Address: "grpc.trongrid.io:50051",
            UseTLS:  true,
        },
    },
    Blockchain: "tron", // Label for metrics (default: "tron")
    Metrics:    metrics,
}

tron, err := client.New(cfg)
```

### Custom MetricsCollector

Implement the `MetricsCollector` interface to use your own metrics:

```go
type MetricsCollector interface {
    RecordRequest(blockchain, method, status string, duration time.Duration)
    RecordRetry(blockchain, method string)
    SetPoolHealth(blockchain string, total, healthy, disabled int)
}
```

Example with external metrics:

```go
cfg := client.Config{
    Nodes:      nodes,
    Blockchain: "tron",
    Metrics:    myExternalMetrics, // any MetricsCollector implementation
}
```

### Available Metrics

| Metric                        | Type      | Labels                           | Description                              |
| ----------------------------- | --------- | -------------------------------- | ---------------------------------------- |
| `gotron_rpc_requests_total`   | Counter   | `blockchain`, `method`, `status` | Total number of RPC requests             |
| `gotron_rpc_duration_seconds` | Histogram | `blockchain`, `method`           | RPC request duration in seconds          |
| `gotron_rpc_in_flight`        | Gauge     | -                                | Number of requests currently in progress |
| `gotron_rpc_retries_total`    | Counter   | `blockchain`, `method`           | Total number of RPC retries              |
| `gotron_rpc_pool_total`       | Gauge     | `blockchain`                     | Total number of nodes in the pool        |
| `gotron_rpc_pool_healthy`     | Gauge     | `blockchain`                     | Number of healthy nodes in the pool      |
| `gotron_rpc_pool_disabled`    | Gauge     | `blockchain`                     | Number of disabled nodes in the pool     |

The `pool_*` gauges are kept up to date by `HealthAwareTransport` on every node
state transition (and once at construction).

### Example Prometheus Queries

```promql
# Request rate per method
rate(gotron_rpc_requests_total{blockchain="tron"}[5m])

# Error rate
rate(gotron_rpc_requests_total{blockchain="tron",status="error"}[5m])

# P99 latency
histogram_quantile(0.99, rate(gotron_rpc_duration_seconds_bucket{blockchain="tron"}[5m]))

# Current in-flight requests
gotron_rpc_in_flight
```

## Package Structure

```text
gotron/
├── tron.go                  # High-level wrapper and constants
├── pkg/
│   ├── address/             # Address generation, validation, BIP39/BIP44
│   ├── client/              # Client implementation
│   │   ├── client.go        # Client initialization
│   │   ├── config.go        # Configuration (Nodes, NodeConfig)
│   │   ├── transport.go     # Transport interface
│   │   ├── transport_grpc.go # gRPC transport implementation
│   │   ├── transport_http.go # HTTP transport implementation
│   │   ├── transport_roundrobin.go # Round-robin load balancer (legacy)
│   │   ├── transport_metrics.go    # Metrics-recording wrapper
│   │   ├── health.go               # HealthAwareTransport (default: tier-based fallback + health)
│   │   ├── health_classify.go      # Network vs logical error classifier
│   │   ├── account.go       # Account operations
│   │   ├── transfer.go      # TRX transfers
│   │   ├── trc20.go         # TRC20 token operations
│   │   ├── contract.go      # Deploy and call smart contracts
│   │   ├── abi/             # Contract ABI and call-argument encoding
│   │   ├── resources.go     # Resource delegation
│   │   ├── staking.go       # Stake 2.0 (stake/unstake/withdraw)
│   │   ├── witness.go       # SR voting and rewards
│   │   ├── block.go         # Block queries
│   │   ├── transactions.go  # Transaction operations
│   │   └── ...
│   └── tronutils/           # Utility functions
└── schema/pb/               # Protocol buffer definitions
    ├── api/                 # Tron API definitions
    └── core/                # Core protocol types
```

## Constants

```go
// Resource Types
gotron.Bandwidth
gotron.Energy

// Decimals
gotron.TrxDecimals = 6

// Event Signatures
gotron.Trc20TransferEventSignature
```

## Error Handling

The library provides typed errors for common scenarios:

```go
import "github.com/sxwebdev/gotron/pkg/client"

_, err := tron.GetAccount(ctx, "invalid-address")
if errors.Is(err, client.ErrAccountNotFound) {
  fmt.Println("Account not found")
}

// Other errors:
// - client.ErrInvalidAddress
// - client.ErrInvalidAmount
// - client.ErrInvalidConfig
// - client.ErrTransactionNotFound
// - client.ErrInvalidResourceType
// - client.ErrContractCallFailed — a constant call or an estimate that did not complete
//   (usually a revert); a *client.ContractCallError carries the node's code
// - client.ErrContractNotExist — a call to an address that holds no contract
// - client.ErrAccountExists, client.ErrCreateAccountFeeShort — CreateAccount refusals
// - client.ErrEstimateEnergyUnsupported — EstimateEnergy on a node without the estimate API
// - client.ErrInvalidPermissionID — outside [0,9], or witness permission 1 asked to sign
// - client.ErrInvalidPermission — a malformed permission, or one whose type a node reported
//   as a name this SDK does not know
// - client.ErrPermissionNotFound — the account has no permission with that id
// - client.ErrPermissionDenied — the signer holds no key in the permission, is below its
//   threshold, or the permission does not allow that contract type
//
// Structured errors, matched with errors.As:
// - *client.ContractValidateError — the node refused to build the transaction because
//   the request is wrong; retrying elsewhere gives the same answer
// - *client.BroadcastError, *client.TransportError, *client.HTTPStatusError
// - client.ErrNoHealthyNodes — every node of every tier is currently unhealthy
```

## Advanced Usage

### Address Generator with Custom Derivation

```go
import "github.com/sxwebdev/gotron/pkg/address"

// Create address generator
generator := address.NewGenerator(mnemonic, "passphrase")

// Customize BIP44 path
generator.
  SetBipPurpose(44).
  SetCoinType(195).
  SetAccount(0)

// Generate multiple addresses
for i := uint32(0); i < 10; i++ {
  addr, err := generator.Generate(i)
  if err != nil {
      log.Fatal(err)
  }
  fmt.Printf("Address %d: %s\n", i, addr.Address)
}
```

## Documentation

- [pkg.go.dev](https://pkg.go.dev/github.com/sxwebdev/gotron) — API reference.
- [Agent skill](skills/gotron/SKILL.md) — integration guide: connecting, typed amounts, the
  build → sign → broadcast → confirm cycle, recipes, error handling, transport differences
  ([full API](skills/gotron/references/api-surface.md), [errors and constants](skills/gotron/references/constants.md)).

For contributors — how the library works inside:

- [Architecture](docs/architecture.md) — layers, client wiring, error internals, design rules.
- [Transport layer](docs/transport.md) — gRPC/HTTP/health-aware/metrics transports, how java-tron's
  HTTP JSON is decoded, the remaining gRPC/HTTP differences, adding an RPC method.
- [Testing](docs/testing.md) — unit, public-node and local private-network tests.

## Testing

```bash
go test ./pkg/...                          # unit tests, no network
go test ./tests/...                        # integration tests against public Tron nodes

make localnet-up && make test-local        # write paths and gRPC/HTTP parity on a local
make localnet-down                         # single-witness java-tron (Docker)
```

See [docs/testing.md](docs/testing.md) for details.

## License

MIT License - see [LICENSE](LICENSE) file for details.

## Contributing

Contributions are welcome! Please feel free to submit issues and pull requests.

## Resources

- [Tron Documentation](https://developers.tron.network/)
- [TronGrid API](https://www.trongrid.io/)
- [pkg.go.dev Documentation](https://pkg.go.dev/github.com/sxwebdev/gotron)
