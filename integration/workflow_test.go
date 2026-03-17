package integration

import (
	"encoding/hex"
	"math/big"
	"testing"

	"github.com/BoyaaLabs/boyaa-client/common"
	"github.com/BoyaaLabs/boyaa-client/ethereum"
)

func TestWorkflow_QueryAccountState(t *testing.T) {
	ec := dial(t, rpcURL(t))
	account := testAccount2()
	if account == (common.Address{}) {
		account = requireAccount(t)
	}

	t.Log("=== Workflow: Query complete account state ===")

	c1, cancel1 := ctx()
	blockNum, err := ec.BlockNumber(c1)
	cancel1()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("1. Latest block: %d", blockNum)

	c2, cancel2 := ctx()
	chainID, err := ec.ChainID(c2)
	cancel2()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("2. Chain ID: %s", chainID)

	c3, cancel3 := ctx()
	bal, err := ec.BalanceAt(c3, account, nil)
	cancel3()
	if err != nil {
		t.Fatal(err)
	}
	ethVal := new(big.Float).Quo(new(big.Float).SetInt(bal), new(big.Float).SetFloat64(1e18))
	t.Logf("3. Balance: %.6f native token", ethVal)

	c4, cancel4 := ctx()
	nonce, err := ec.NonceAt(c4, account, nil)
	cancel4()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("4. Nonce: %d", nonce)

	c5, cancel5 := ctx()
	gasPrice, err := ec.SuggestGasPrice(c5)
	cancel5()
	if err != nil {
		t.Fatal(err)
	}
	gpGwei := new(big.Float).Quo(new(big.Float).SetInt(gasPrice), new(big.Float).SetFloat64(1e9))
	t.Logf("5. Gas price: %.2f Gwei", gpGwei)

	c6, cancel6 := ctx()
	header, err := ec.HeaderByNumber(c6, nil)
	cancel6()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("6. Latest header: #%d baseFee=%v", header.Number.Uint64(), header.BaseFee)

	t.Log("=== Workflow complete ===")
}

func TestWorkflow_InspectTransaction(t *testing.T) {
	ec := dial(t, rpcURL(t))
	blockNumber := testBlockNumberU64(t)

	t.Log("=== Workflow: Inspect a transaction end-to-end ===")

	c1, cancel1 := ctx()
	block, err := ec.BlockByNumber(c1, big.NewInt(int64(blockNumber)))
	cancel1()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("1. Block #%d: %d transactions", block.NumberU64(), len(block.Transactions()))
	if len(block.Transactions()) == 0 {
		t.Skip("no transactions in specified block")
	}

	tx := block.Transactions()[0]
	t.Logf("2. Transaction: %s", tx.Hash().Hex())
	t.Logf("   Type=%d Nonce=%d Gas=%d Value=%s", tx.Type(), tx.Nonce(), tx.Gas(), tx.Value())

	c3, cancel3 := ctx()
	receipt, err := ec.TransactionReceipt(c3, tx.Hash())
	cancel3()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("3. Receipt: status=%d gasUsed=%d logs=%d", receipt.Status, receipt.GasUsed, len(receipt.Logs))

	c4, cancel4 := ctx()
	tx2, isPending, err := ec.TransactionByHash(c4, tx.Hash())
	cancel4()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("4. Re-queried: pending=%v hash=%s", isPending, tx2.Hash().Hex())

	if tx.Hash() != tx2.Hash() {
		t.Fatalf("hash mismatch: block tx %s vs queried %s", tx.Hash().Hex(), tx2.Hash().Hex())
	}
	if tx.Nonce() != tx2.Nonce() {
		t.Fatalf("nonce mismatch: %d vs %d", tx.Nonce(), tx2.Nonce())
	}
	t.Log("5. Consistency check passed")

	t.Log("=== Workflow complete ===")
}

func TestWorkflow_ContractInteraction(t *testing.T) {
	ec := dial(t, rpcURL(t))
	contract := requireContract(t)
	account := testAccount2()
	if account == (common.Address{}) {
		account = requireAccount(t)
	}

	t.Log("=== Workflow: Read-only contract interaction ===")

	c1, cancel1 := ctx()
	code, err := ec.CodeAt(c1, contract, nil)
	cancel1()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("1. Contract %s: %d bytes of code", contract.Hex(), len(code))
	if len(code) == 0 {
		t.Skip("contract has no code")
	}

	// name()
	c2, cancel2 := ctx()
	nameResult, err := ec.CallContract(c2, ethereum.CallMsg{
		To:   &contract,
		Data: common.FromHex("0x06fdde03"),
	}, nil)
	cancel2()
	if err != nil {
		t.Logf("2. name() call failed (may not be ERC20): %v", err)
	} else if len(nameResult) >= 96 {
		strLen := new(big.Int).SetBytes(nameResult[32:64]).Uint64()
		if strLen > 0 && 64+strLen <= uint64(len(nameResult)) {
			t.Logf("2. name() = %q", string(nameResult[64:64+strLen]))
		}
	}

	// symbol()
	c3, cancel3 := ctx()
	symbolResult, err := ec.CallContract(c3, ethereum.CallMsg{
		To:   &contract,
		Data: common.FromHex("0x95d89b41"),
	}, nil)
	cancel3()
	if err != nil {
		t.Logf("3. symbol() call failed: %v", err)
	} else if len(symbolResult) >= 96 {
		strLen := new(big.Int).SetBytes(symbolResult[32:64]).Uint64()
		if strLen > 0 && 64+strLen <= uint64(len(symbolResult)) {
			t.Logf("3. symbol() = %q", string(symbolResult[64:64+strLen]))
		}
	}

	// decimals()
	c4, cancel4 := ctx()
	decResult, err := ec.CallContract(c4, ethereum.CallMsg{
		To:   &contract,
		Data: common.FromHex("0x313ce567"),
	}, nil)
	cancel4()
	if err != nil {
		t.Logf("4. decimals() call failed: %v", err)
	} else if len(decResult) >= 32 {
		decimals := new(big.Int).SetBytes(decResult[:32])
		t.Logf("4. decimals() = %s", decimals)
	}

	// EstimateGas for balanceOf
	balOfData := common.FromHex("0x70a08231")
	paddedAddr := make([]byte, 32)
	copy(paddedAddr[12:], account.Bytes())
	balOfData = append(balOfData, paddedAddr...)

	c5, cancel5 := ctx()
	gas, err := ec.EstimateGas(c5, ethereum.CallMsg{
		To:   &contract,
		Data: balOfData,
	})
	cancel5()
	if err != nil {
		t.Logf("5. EstimateGas for balanceOf failed: %v", err)
	} else {
		t.Logf("5. EstimateGas for balanceOf(): %d", gas)
	}

	// Storage slot 0
	c6, cancel6 := ctx()
	storage, err := ec.StorageAt(c6, contract, common.Hash{}, nil)
	cancel6()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("6. Storage slot 0: 0x%s", hex.EncodeToString(storage))

	t.Log("=== Workflow complete ===")
}
