package integration

import (
	"encoding/hex"
	"math/big"
	"testing"

	"github.com/BoyaaLabs/boyaa-client/common"
)

// ============================================================
// Confirmed state
// ============================================================

func TestBalanceAt(t *testing.T) {
	ec := dial(t, rpcURL(t))
	account := requireAccount(t)

	c, cancel := ctx()
	defer cancel()

	bal, err := ec.BalanceAt(c, account, nil)
	if err != nil {
		t.Fatal(err)
	}
	ethVal := new(big.Float).Quo(new(big.Float).SetInt(bal), new(big.Float).SetFloat64(1e18))
	t.Logf("Balance of %s: %s wei (%.6f native)", account.Hex(), bal, ethVal)
}

func TestBalanceAt_AtBlock(t *testing.T) {
	ec := dial(t, rpcURL(t))
	account := requireAccount(t)
	blockNumber := testBlockNumberU64(t)

	c, cancel := ctx()
	defer cancel()

	bal, err := ec.BalanceAt(c, account, big.NewInt(int64(blockNumber)))
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Balance of %s at block #%d: %s wei", account.Hex(), blockNumber, bal)
}

func TestNonceAt(t *testing.T) {
	ec := dial(t, rpcURL(t))
	account := requireAccount(t)

	c, cancel := ctx()
	defer cancel()

	nonce, err := ec.NonceAt(c, account, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Nonce of %s: %d", account.Hex(), nonce)
}

func TestCodeAt(t *testing.T) {
	ec := dial(t, rpcURL(t))
	contract := requireAccount(t)

	c, cancel := ctx()
	defer cancel()

	code, err := ec.CodeAt(c, contract, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Code of %s: %d bytes", contract.Hex(), len(code))
	if len(code) == 0 {
		t.Log("  (no code - EOA or empty contract)")
	} else {
		preview := code
		if len(preview) > 32 {
			preview = preview[:32]
		}
		t.Logf("  First 32 bytes: 0x%s", hex.EncodeToString(preview))
	}
}

func TestStorageAt(t *testing.T) {
	ec := dial(t, rpcURL(t))
	contract := requireAccount(t)
	slot := common.HexToHash("0x0000000000000000000000000000000000000000000000000000000000000000")

	c, cancel := ctx()
	defer cancel()

	val, err := ec.StorageAt(c, contract, slot, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Storage of %s at slot 0: 0x%s", contract.Hex(), hex.EncodeToString(val))
}

// ============================================================
// Pending state
// ============================================================

func TestPendingBalanceAt(t *testing.T) {
	ec := dial(t, rpcURL(t))
	account := requireAccount(t)

	c, cancel := ctx()
	defer cancel()

	bal, err := ec.PendingBalanceAt(c, account)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Pending balance of %s: %s wei", account.Hex(), bal)
}

func TestPendingNonceAt(t *testing.T) {
	ec := dial(t, rpcURL(t))
	account := requireAccount(t)

	c, cancel := ctx()
	defer cancel()

	nonce, err := ec.PendingNonceAt(c, account)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Pending nonce of %s: %d", account.Hex(), nonce)
}

func TestPendingCodeAt(t *testing.T) {
	ec := dial(t, rpcURL(t))
	contract := requireAccount(t)

	c, cancel := ctx()
	defer cancel()

	code, err := ec.PendingCodeAt(c, contract)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Pending code of %s: %d bytes", contract.Hex(), len(code))
}

func TestPendingTransactionCount(t *testing.T) {
	ec := dial(t, rpcURL(t))

	c, cancel := ctx()
	defer cancel()

	count, err := ec.PendingTransactionCount(c)
	if err != nil {
		t.Logf("PendingTransactionCount error: %v", err)
		t.Skip("not supported")
	}
	t.Logf("Pending transaction count: %d", count)
}
