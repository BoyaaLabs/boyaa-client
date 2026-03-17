# boyaa-client

A lightweight, **read-only** Go SDK for Boyaa Chain (EVM-compatible) via JSON-RPC 2.0.

Zero external dependencies. API mirrors `go-ethereum/ethclient` with native support for Boyaa's extended transaction type (`0x76`).

> **Read-only** — this SDK does not sign or broadcast transactions.

## Quick Start

```go
client, _ := ethclient.Dial("http://localhost:8545")
defer client.Close()

ctx := context.Background()

chainID, _ := client.ChainID(ctx)
balance, _ := client.BalanceAt(ctx, common.HexToAddress("0x..."), nil)
block, _   := client.BlockByNumber(ctx, nil) // latest
```

### Boyaa 0x76 Transaction Extensions

```go
tx, _, _ := client.TransactionByHash(ctx, txHash)

if tx.Type() == 0x76 {
    tx.Calls()              // batched calls
    tx.NonceKey()           // multi-dimensional nonce channel
    tx.HasFeePayer()        // third-party gas sponsorship
    tx.ValidBefore()        // validity time window
    tx.SignatureType()      // e.g. "secp256k1"
}
```

## API Overview

| Category | Methods |
|---|---|
| **Chain** | `ChainID` · `BlockNumber` · `NetworkID` · `PeerCount` · `SyncProgress` |
| **Block** | `HeaderByNumber/Hash` · `BlockByNumber/Hash` · `BlockReceipts` |
| **Transaction** | `TransactionByHash` · `TransactionReceipt` · `TransactionCount` · `TransactionInBlock` · `TransactionSender` |
| **State** | `BalanceAt` · `NonceAt` · `CodeAt` · `StorageAt` (+ `*AtHash` variants) |
| **Pending** | `PendingBalanceAt` · `PendingNonceAt` · `PendingCodeAt` · `PendingStorageAt` · `PendingTransactionCount` |
| **Call** | `CallContract` · `CallContractAtHash` · `PendingCallContract` |
| **Gas & Fee** | `SuggestGasPrice` · `SuggestGasTipCap` · `BlobBaseFee` · `FeeHistory` · `EstimateGas` |
| **Logs** | `FilterLogs` |

## Project Structure

```
common/       Address, Hash, hex helpers
hexutil/      JSON hex codec (Big, Bytes, Uint64)
rpc/          JSON-RPC 2.0 HTTP client (single + batch)
ethereum/     Shared types (CallMsg, FilterQuery, FeeHistory, SyncProgress)
types/        On-chain structs (Block, Header, Transaction, Receipt, Log …)
ethclient/    Typed read-only client (core package)
integration/  End-to-end tests against a live node (env-var driven)
```

## Integration Tests

Tests run against a real RPC node. All parameters are injected via environment variables — no hardcoded addresses or endpoints.

```bash
cp integration/.env.example integration/.env   # fill in real values

export $(grep -v '^#' integration/.env | xargs)
go test -v ./integration/ -count=1
```

Tests auto-skip when `BOYAA_TEST_RPC_URL` is not set.

| Variable | Required | Description |
|---|---|---|
| `BOYAA_TEST_RPC_URL` | **yes** | JSON-RPC endpoint |
| `BOYAA_TEST_BLOCK_NUMBER` | no | Known block number |
| `BOYAA_TEST_BLOCK_HASH` | no | Known block hash |
| `BOYAA_TEST_TX_HASH` | no | Known transaction hash |
| `BOYAA_TEST_ACCOUNT` | no | Primary test account |
| `BOYAA_TEST_ACCOUNT_2` | no | Secondary test account |
| `BOYAA_TEST_CONTRACT` | no | ERC-20 contract address |
| `BOYAA_TEST_LOG_FROM_BLOCK` | no | Log filter start block |
| `BOYAA_TEST_LOG_TO_BLOCK` | no | Log filter end block |

## Requirements

- Go 1.24+
- No external dependencies (stdlib only)
