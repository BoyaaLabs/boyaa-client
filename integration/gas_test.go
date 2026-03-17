package integration

import (
	"fmt"
	"math/big"
	"testing"

	"github.com/BoyaaLabs/boyaa-client/common"
	"github.com/BoyaaLabs/boyaa-client/ethereum"
)

func TestSuggestGasPrice(t *testing.T) {
	ec := dial(t, rpcURL(t))
	c, cancel := ctx()
	defer cancel()

	price, err := ec.SuggestGasPrice(c)
	if err != nil {
		t.Fatal(err)
	}
	gwei := new(big.Float).Quo(new(big.Float).SetInt(price), new(big.Float).SetFloat64(1e9))
	t.Logf("SuggestGasPrice: %s wei (%.2f Gwei)", price, gwei)
}

func TestSuggestGasTipCap(t *testing.T) {
	ec := dial(t, rpcURL(t))
	c, cancel := ctx()
	defer cancel()

	tip, err := ec.SuggestGasTipCap(c)
	if err != nil {
		t.Fatal(err)
	}
	gwei := new(big.Float).Quo(new(big.Float).SetInt(tip), new(big.Float).SetFloat64(1e9))
	t.Logf("SuggestGasTipCap: %s wei (%.2f Gwei)", tip, gwei)
}

func TestBlobBaseFee(t *testing.T) {
	ec := dial(t, rpcURL(t))
	c, cancel := ctx()
	defer cancel()

	fee, err := ec.BlobBaseFee(c)
	if err != nil {
		t.Logf("BlobBaseFee error: %v", err)
		t.Skip("eth_blobBaseFee not available")
	}
	t.Logf("BlobBaseFee: %s wei", fee)
}

func TestFeeHistory(t *testing.T) {
	ec := dial(t, rpcURL(t))
	blockCount := uint64(5)
	rewardPercentiles := []float64{25, 50, 75}

	c, cancel := ctx()
	defer cancel()

	fh, err := ec.FeeHistory(c, blockCount, nil, rewardPercentiles)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("FeeHistory:")
	t.Logf("  OldestBlock:  %s", fh.OldestBlock)
	t.Logf("  BaseFee:      %d entries", len(fh.BaseFee))
	t.Logf("  GasUsedRatio: %v", fh.GasUsedRatio)
	t.Logf("  Reward:       %d blocks", len(fh.Reward))
	for i, r := range fh.Reward {
		if i >= 3 {
			t.Logf("  ... (%d more)", len(fh.Reward)-3)
			break
		}
		vals := make([]string, len(r))
		for j, v := range r {
			vals[j] = v.String()
		}
		t.Logf("  Reward[%d]: %v", i, vals)
	}
}

func TestEstimateGas(t *testing.T) {
	ec := dial(t, rpcURL(t))
	account2 := testAccount2()
	if account2 == (common.Address{}) {
		t.Skip("BOYAA_TEST_ACCOUNT_2 not set")
	}

	from := common.HexToAddress("0x0000000000000000000000000000000000000000")
	value := big.NewInt(1)

	c, cancel := ctx()
	defer cancel()

	msg := ethereum.CallMsg{
		From:  from,
		To:    &account2,
		Value: value,
	}
	gas, err := ec.EstimateGas(c, msg)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("EstimateGas (transfer %s -> %s, value=%s): %d gas",
		from.Hex(), account2.Hex(), value, gas)
}

func TestWorkflow_FeeAnalysis(t *testing.T) {
	ec := dial(t, rpcURL(t))

	t.Log("=== Workflow: Fee market analysis ===")

	c1, cancel1 := ctx()
	gasPrice, err := ec.SuggestGasPrice(c1)
	cancel1()
	if err != nil {
		t.Fatal(err)
	}
	gpGwei := new(big.Float).Quo(new(big.Float).SetInt(gasPrice), new(big.Float).SetFloat64(1e9))
	t.Logf("1. Current gas price: %.4f Gwei", gpGwei)

	c2, cancel2 := ctx()
	tip, err := ec.SuggestGasTipCap(c2)
	cancel2()
	if err != nil {
		t.Fatal(err)
	}
	tipGwei := new(big.Float).Quo(new(big.Float).SetInt(tip), new(big.Float).SetFloat64(1e9))
	t.Logf("2. Suggested tip: %.4f Gwei", tipGwei)

	c3, cancel3 := ctx()
	header, err := ec.HeaderByNumber(c3, nil)
	cancel3()
	if err != nil {
		t.Fatal(err)
	}
	if header.BaseFee != nil {
		bfGwei := new(big.Float).Quo(new(big.Float).SetInt(header.BaseFee), new(big.Float).SetFloat64(1e9))
		t.Logf("3. Current base fee: %.4f Gwei", bfGwei)
	} else {
		t.Log("3. Base fee: not available (pre-EIP-1559)")
	}

	c4, cancel4 := ctx()
	fh, err := ec.FeeHistory(c4, 10, nil, []float64{10, 50, 90})
	cancel4()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("4. Fee history (last 10 blocks from %s):", fh.OldestBlock)
	for i, ratio := range fh.GasUsedRatio {
		if i >= 5 {
			t.Logf("   ... (%d more)", len(fh.GasUsedRatio)-5)
			break
		}
		baseFeeStr := "N/A"
		if i < len(fh.BaseFee) {
			bf := new(big.Float).Quo(new(big.Float).SetInt(fh.BaseFee[i]), new(big.Float).SetFloat64(1e9))
			baseFeeStr = fmt.Sprintf("%.4f Gwei", bf)
		}
		t.Logf("   Block+%d: gasUsedRatio=%.4f baseFee=%s", i, ratio, baseFeeStr)
	}

	t.Log("=== Workflow complete ===")
}
