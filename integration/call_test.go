package integration

import (
	"encoding/hex"
	"math/big"
	"testing"

	"github.com/BoyaaLabs/boyaa-client/common"
	"github.com/BoyaaLabs/boyaa-client/ethereum"
)

func TestCallContract_Name(t *testing.T) {
	ec := dial(t, rpcURL(t))
	contract := requireContract(t)

	c, cancel := ctx()
	defer cancel()

	// name() selector = 0x06fdde03
	msg := ethereum.CallMsg{
		To:   &contract,
		Data: common.FromHex("0x06fdde03"),
	}
	result, err := ec.CallContract(c, msg, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("CallContract name() on %s: 0x%s (%d bytes)", contract.Hex(), hex.EncodeToString(result), len(result))
	if len(result) >= 96 {
		strLen := new(big.Int).SetBytes(result[32:64]).Uint64()
		if strLen > 0 && 64+strLen <= uint64(len(result)) {
			t.Logf("  Decoded name: %q", string(result[64:64+strLen]))
		}
	}
}

func TestCallContract_TotalSupply(t *testing.T) {
	ec := dial(t, rpcURL(t))
	contract := requireContract(t)

	c, cancel := ctx()
	defer cancel()

	// totalSupply() selector = 0x18160ddd
	msg := ethereum.CallMsg{
		To:   &contract,
		Data: common.FromHex("0x18160ddd"),
	}
	result, err := ec.CallContract(c, msg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) >= 32 {
		supply := new(big.Int).SetBytes(result[:32])
		t.Logf("totalSupply() of %s: %s", contract.Hex(), supply)
	} else {
		t.Logf("totalSupply() raw: 0x%s", hex.EncodeToString(result))
	}
}

func TestCallContract_BalanceOf(t *testing.T) {
	ec := dial(t, rpcURL(t))
	contract := requireContract(t)
	account := testAccount2()
	if account == (common.Address{}) {
		account = requireAccount(t)
	}

	c, cancel := ctx()
	defer cancel()

	// balanceOf(address) selector = 0x70a08231
	data := common.FromHex("0x70a08231")
	paddedAddr := make([]byte, 32)
	copy(paddedAddr[12:], account.Bytes())
	data = append(data, paddedAddr...)

	msg := ethereum.CallMsg{
		To:   &contract,
		Data: data,
	}
	result, err := ec.CallContract(c, msg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) >= 32 {
		balance := new(big.Int).SetBytes(result[:32])
		t.Logf("balanceOf(%s) on %s: %s", account.Hex(), contract.Hex(), balance)
	}
}
