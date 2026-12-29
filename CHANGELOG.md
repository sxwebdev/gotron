# Changelog

## v0.2.0

Gotron no longer depends on go-ethereum. The SDK uses its own ABI codec
and Decred secp256k1 for signing in both CGO and pure Go builds.
Requires Go 1.27 or later.

### Breaking changes and migration

- Address keys, `SignTransaction`, `VerifySignature`, `RecoverPublicKey` and
  `PubkeyToAddress` use native key pointers from
  `github.com/decred/dcrd/dcrec/secp256k1/v4`. Pass `signer.PrivateKey` to
  `SignTransaction` and call `signer.PrivateKey.Zero()` after the last signature.
- Address JSON contains only the base58 address. Use `PrivateKeyHex()` and
  `PublicKeyHex()` for explicit hex export.
- `abi.GetParser` and `abi.GetInputsParser` return Gotron's `abi.Arguments`.
  Use its `Pack` and `Unpack` methods without a selector. Decoded addresses
  are base58 strings, integers are `*big.Int`, byte strings are `[]byte` and
  arrays are `[]any`. The codec rejects out-of-range integers and
  non-canonical encodings.
- `abi.LoadFromJSON` rejects unquoted JSON numbers before packing. Pass
  integer arguments as decimal or hexadecimal strings, including array elements.
- Replace `tronutils.ToHex` with `tronutils.BytesToHexString`. Empty input
  returns `0x`. `ToHexArray` keeps its existing behavior for empty entries.

### Validation and reliability

- HTTP and ABI decoding use `encoding/json/v2`. Duplicate keys, invalid
  UTF-8 and trailing JSON values are rejected. Large balances retain their
  full integer precision.
- HTTP transaction builders compute the ID from `raw_data_hex` and reject
  mismatched IDs or bytes that would change when serialized for signing.
- `VerifySignature` checks the recovery ID and requires a low-S signature.
- Closing a health-aware transport cancels in-flight probes and closes
  each underlying transport once, even under concurrent calls.

## v0.1.0

First tagged release of the Go SDK for TRON. Requires Go 1.27 or later.

- Connect to nodes over gRPC or HTTP with health checks and failover.
- Manage addresses, sign and broadcast transactions, and work with TRC20
  tokens, staking and resource delegations.

### Restoring wallets created with earlier revisions

`FromMnemonic` and `Generator.Generate` use `go-bip39` v1.0.0 and its
`Codec.Seed` method. It applies Unicode NFKD normalization to both the
mnemonic and the passphrase. Earlier revisions used the original bytes,
so **the same visible passphrase can select a different wallet**.
Passphrase whitespace remains significant. After normalization, mnemonic
words must have a single space between them with no leading or trailing
spaces.

Before upgrading, compare a derived address with a known address at the
same derivation index. If they differ, recover the wallet with the original
software and the exact original inputs. See the [address examples](README.md#generate-addresses).
