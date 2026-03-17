package integration

import (
	"encoding/hex"
	"math/big"
	"testing"

	"github.com/BoyaaLabs/boyaa-client/common"
)

func TestTransactionByHash(t *testing.T) {
	ec := dial(t, rpcURL(t))

	txHash := testTxHash()

	if txHash == (common.Hash{}) {
		blockNumber := testBlockNumberU64(t)
		c1, cancel1 := ctx()
		block, err := ec.BlockByNumber(c1, big.NewInt(int64(blockNumber)))
		cancel1()
		if err != nil {
			t.Fatal(err)
		}
		if len(block.Transactions()) == 0 {
			t.Skip("block has no transactions")
		}
		txHash = block.Transactions()[0].Hash()
	}

	c, cancel := ctx()
	defer cancel()
	tx, isPending, err := ec.TransactionByHash(c, txHash)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Transaction %s:", txHash.Hex())
	t.Logf("  IsPending: %v", isPending)
	t.Logf("  Type:      %d", tx.Type())
	t.Logf("  Nonce:     %d", tx.Nonce())
	t.Logf("  Gas:       %d", tx.Gas())
	t.Logf("  GasPrice:  %s", tx.GasPrice())
	t.Logf("  Value:     %s", tx.Value())
	t.Logf("  To:        %v", tx.To())
	if tx.GasFeeCap().Sign() > 0 {
		t.Logf("  GasFeeCap: %s", tx.GasFeeCap())
		t.Logf("  GasTipCap: %s", tx.GasTipCap())
	}
	if tx.ChainId().Sign() > 0 {
		t.Logf("  ChainId:   %s", tx.ChainId())
	}
	if data := tx.Data(); len(data) > 0 {
		preview := data
		if len(preview) > 32 {
			preview = preview[:32]
		}
		t.Logf("  Data:      0x%s... (%d bytes)", hex.EncodeToString(preview), len(data))
	}
}

func TestTransactionReceipt(t *testing.T) {
	ec := dial(t, rpcURL(t))

	txHash := testTxHash()

	if txHash == (common.Hash{}) {
		blockNumber := testBlockNumberU64(t)
		c1, cancel1 := ctx()
		block, err := ec.BlockByNumber(c1, big.NewInt(int64(blockNumber)))
		cancel1()
		if err != nil {
			t.Fatal(err)
		}
		if len(block.Transactions()) == 0 {
			t.Skip("no transactions in block")
		}
		txHash = block.Transactions()[0].Hash()
	}

	c, cancel := ctx()
	defer cancel()
	receipt, err := ec.TransactionReceipt(c, txHash)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Receipt for %s:", txHash.Hex())
	t.Logf("  Status:      %d", receipt.Status)
	t.Logf("  GasUsed:     %d", receipt.GasUsed)
	t.Logf("  BlockNumber: %s", receipt.BlockNumber)
	t.Logf("  Logs:        %d", len(receipt.Logs))
	if receipt.EffectiveGasPrice != nil {
		t.Logf("  EffGasPrice: %s", receipt.EffectiveGasPrice)
	}
	for i, log := range receipt.Logs {
		t.Logf("  Log[%d]: addr=%s topics=%d data=%d bytes",
			i, log.Address.Hex(), len(log.Topics), len(log.Data))
		if i >= 2 {
			t.Logf("  ... (%d more logs)", len(receipt.Logs)-3)
			break
		}
	}
}

func TestTransactionCount(t *testing.T) {
	ec := dial(t, rpcURL(t))
	blockNumber := testBlockNumberU64(t)

	c1, cancel1 := ctx()
	header, err := ec.HeaderByNumber(c1, big.NewInt(int64(blockNumber)))
	cancel1()
	if err != nil {
		t.Fatal(err)
	}
	blockHash := header.HashValue

	c, cancel := ctx()
	defer cancel()
	count, err := ec.TransactionCount(c, blockHash)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("TransactionCount for block #%d (%s): %d", blockNumber, blockHash.Hex(), count)
}

func TestTransactionInBlock(t *testing.T) {
	ec := dial(t, rpcURL(t))
	blockNumber := testBlockNumberU64(t)
	txIndex := uint(0)

	c1, cancel1 := ctx()
	header, err := ec.HeaderByNumber(c1, big.NewInt(int64(blockNumber)))
	cancel1()
	if err != nil {
		t.Fatal(err)
	}
	blockHash := header.HashValue

	c2, cancel2 := ctx()
	count, err := ec.TransactionCount(c2, blockHash)
	cancel2()
	if err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Skip("block has no transactions")
	}

	c, cancel := ctx()
	defer cancel()
	tx, err := ec.TransactionInBlock(c, blockHash, txIndex)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Tx[%d] in block #%d: hash=%s nonce=%d gas=%d value=%s",
		txIndex, blockNumber, tx.Hash().Hex(), tx.Nonce(), tx.Gas(), tx.Value())
}

func TestTransactionSender(t *testing.T) {
	ec := dial(t, rpcURL(t))
	blockNumber := testBlockNumberU64(t)
	txIndex := uint(0)

	c1, cancel1 := ctx()
	header, err := ec.HeaderByNumber(c1, big.NewInt(int64(blockNumber)))
	cancel1()
	if err != nil {
		t.Fatal(err)
	}
	blockHash := header.HashValue

	c2, cancel2 := ctx()
	count, err := ec.TransactionCount(c2, blockHash)
	cancel2()
	if err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Skip("block has no transactions")
	}

	c3, cancel3 := ctx()
	tx, err := ec.TransactionInBlock(c3, blockHash, txIndex)
	cancel3()
	if err != nil {
		t.Fatal(err)
	}

	c, cancel := ctx()
	defer cancel()
	sender, err := ec.TransactionSender(c, tx, blockHash, txIndex)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Sender of tx[%d] %s: %s", txIndex, tx.Hash().Hex(), sender.Hex())
}
