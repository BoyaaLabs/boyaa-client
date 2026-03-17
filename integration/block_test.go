package integration

import (
	"math/big"
	"testing"

	"github.com/BoyaaLabs/boyaa-client/common"
	"github.com/BoyaaLabs/boyaa-client/rpc"
)

func TestHeaderByNumber(t *testing.T) {
	ec := dial(t, rpcURL(t))
	blockNumber := testBlockNumberU64(t)

	c, cancel := ctx()
	defer cancel()

	header, err := ec.HeaderByNumber(c, big.NewInt(int64(blockNumber)))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Header #%d:", blockNumber)
	t.Logf("  Hash:       %s", header.HashValue.Hex())
	t.Logf("  ParentHash: %s", header.ParentHash.Hex())
	t.Logf("  StateRoot:  %s", header.Root.Hex())
	t.Logf("  GasLimit:   %d", header.GasLimit)
	t.Logf("  GasUsed:    %d", header.GasUsed)
	t.Logf("  Timestamp:  %d", header.Time)
	t.Logf("  Miner:      %s", header.Coinbase.Hex())
	if header.BaseFee != nil {
		t.Logf("  BaseFee:    %s", header.BaseFee)
	}
	if header.Number == nil {
		t.Fatal("header.Number is nil")
	}
	if header.Number.Uint64() != blockNumber {
		t.Fatalf("expected block %d, got %d", blockNumber, header.Number.Uint64())
	}
}

func TestHeaderByNumber_Latest(t *testing.T) {
	ec := dial(t, rpcURL(t))
	c, cancel := ctx()
	defer cancel()

	header, err := ec.HeaderByNumber(c, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Latest header: #%d hash=%s", header.Number.Uint64(), header.HashValue.Hex())
}

func TestBlockByNumber(t *testing.T) {
	ec := dial(t, rpcURL(t))
	blockNumber := testBlockNumberU64(t)

	c, cancel := ctx()
	defer cancel()

	block, err := ec.BlockByNumber(c, big.NewInt(int64(blockNumber)))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Block #%d:", blockNumber)
	t.Logf("  Hash:         %s", block.Hash().Hex())
	t.Logf("  Transactions: %d", len(block.Transactions()))
	t.Logf("  Uncles:       %d", len(block.Uncles()))
	t.Logf("  GasUsed:      %d", block.GasUsed())
	t.Logf("  Time:         %d", block.Time())
	if ws := block.Withdrawals(); ws != nil {
		t.Logf("  Withdrawals:  %d", len(ws))
	}
	for i, tx := range block.Transactions() {
		t.Logf("  Tx[%d]: hash=%s nonce=%d gas=%d to=%v value=%s",
			i, tx.Hash().Hex(), tx.Nonce(), tx.Gas(), tx.To(), tx.Value())
		if i >= 4 {
			t.Logf("  ... (%d more transactions)", len(block.Transactions())-5)
			break
		}
	}
}

func TestBlockByHash(t *testing.T) {
	ec := dial(t, rpcURL(t))

	blockHash := testBlockHash()

	if blockHash == (common.Hash{}) {
		blockNumber := testBlockNumberU64(t)
		c1, cancel1 := ctx()
		header, err := ec.HeaderByNumber(c1, big.NewInt(int64(blockNumber)))
		cancel1()
		if err != nil {
			t.Fatal(err)
		}
		blockHash = header.HashValue
	}

	c, cancel := ctx()
	defer cancel()
	block, err := ec.BlockByHash(c, blockHash)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Block by hash %s: #%d txs=%d", blockHash.Hex(), block.NumberU64(), len(block.Transactions()))
}

func TestHeaderByHash(t *testing.T) {
	ec := dial(t, rpcURL(t))

	blockHash := testBlockHash()

	if blockHash == (common.Hash{}) {
		blockNumber := testBlockNumberU64(t)
		c1, cancel1 := ctx()
		header, err := ec.HeaderByNumber(c1, big.NewInt(int64(blockNumber)))
		cancel1()
		if err != nil {
			t.Fatal(err)
		}
		blockHash = header.HashValue
	}

	c, cancel := ctx()
	defer cancel()
	header, err := ec.HeaderByHash(c, blockHash)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Header by hash: #%d gasLimit=%d", header.Number.Uint64(), header.GasLimit)
}

func TestBlockReceipts(t *testing.T) {
	ec := dial(t, rpcURL(t))
	blockNumber := testBlockNumberU64(t)

	c, cancel := ctx()
	defer cancel()

	bn := rpc.BlockNumber(int64(blockNumber))
	receipts, err := ec.BlockReceipts(c, rpc.BlockNumberOrHash{BlockNumber: &bn})
	if err != nil {
		t.Logf("BlockReceipts error (may not be supported): %v", err)
		t.Skip("eth_getBlockReceipts not available")
	}
	t.Logf("Block #%d receipts: %d", blockNumber, len(receipts))
	for i, r := range receipts {
		t.Logf("  Receipt[%d]: status=%d gasUsed=%d logs=%d txHash=%s",
			i, r.Status, r.GasUsed, len(r.Logs), r.TxHash.Hex())
		if i >= 2 {
			t.Logf("  ... (%d more receipts)", len(receipts)-3)
			break
		}
	}
}
