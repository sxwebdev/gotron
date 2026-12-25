# Changelog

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
