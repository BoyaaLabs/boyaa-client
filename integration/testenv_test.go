package integration

import (
	"math/big"
	"os"
	"strconv"
	"testing"

	"github.com/BoyaaLabs/boyaa-client/common"
)

// Environment variables used by integration tests.
//
//	BOYAA_TEST_RPC_URL          – JSON-RPC endpoint             (required, skip all if empty)
//	BOYAA_TEST_BLOCK_NUMBER     – known block number            (optional, default: latest)
//	BOYAA_TEST_BLOCK_HASH       – known block hash              (optional)
//	BOYAA_TEST_TX_HASH          – known transaction hash        (optional)
//	BOYAA_TEST_ACCOUNT          – primary account address       (optional)
//	BOYAA_TEST_ACCOUNT_2        – secondary account address     (optional)
//	BOYAA_TEST_CONTRACT         – ERC-20 contract address       (optional)
//	BOYAA_TEST_LOG_FROM_BLOCK   – log filter start block        (optional)
//	BOYAA_TEST_LOG_TO_BLOCK     – log filter end block          (optional)

func rpcURL(t *testing.T) string {
	t.Helper()
	u := os.Getenv("BOYAA_TEST_RPC_URL")
	if u == "" {
		t.Skip("BOYAA_TEST_RPC_URL not set, skipping integration test")
	}
	return u
}

func testBlockNumber() *big.Int {
	s := os.Getenv("BOYAA_TEST_BLOCK_NUMBER")
	if s == "" {
		return nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return nil
	}
	return big.NewInt(n)
}

func testBlockNumberU64(t *testing.T) uint64 {
	t.Helper()
	bn := testBlockNumber()
	if bn == nil {
		t.Skip("BOYAA_TEST_BLOCK_NUMBER not set")
	}
	return bn.Uint64()
}

func testBlockHash() common.Hash {
	s := os.Getenv("BOYAA_TEST_BLOCK_HASH")
	if s == "" {
		return common.Hash{}
	}
	return common.HexToHash(s)
}

func testTxHash() common.Hash {
	s := os.Getenv("BOYAA_TEST_TX_HASH")
	if s == "" {
		return common.Hash{}
	}
	return common.HexToHash(s)
}

func testAccount() common.Address {
	s := os.Getenv("BOYAA_TEST_ACCOUNT")
	if s == "" {
		return common.Address{}
	}
	return common.HexToAddress(s)
}

func testAccount2() common.Address {
	s := os.Getenv("BOYAA_TEST_ACCOUNT_2")
	if s == "" {
		return common.Address{}
	}
	return common.HexToAddress(s)
}

func testContract() common.Address {
	s := os.Getenv("BOYAA_TEST_CONTRACT")
	if s == "" {
		return common.Address{}
	}
	return common.HexToAddress(s)
}

func testLogFromBlock() *big.Int {
	s := os.Getenv("BOYAA_TEST_LOG_FROM_BLOCK")
	if s == "" {
		return nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return nil
	}
	return big.NewInt(n)
}

func testLogToBlock() *big.Int {
	s := os.Getenv("BOYAA_TEST_LOG_TO_BLOCK")
	if s == "" {
		return nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return nil
	}
	return big.NewInt(n)
}

func requireAccount(t *testing.T) common.Address {
	t.Helper()
	a := testAccount()
	if a == (common.Address{}) {
		t.Skip("BOYAA_TEST_ACCOUNT not set")
	}
	return a
}

func requireContract(t *testing.T) common.Address {
	t.Helper()
	a := testContract()
	if a == (common.Address{}) {
		t.Skip("BOYAA_TEST_CONTRACT not set")
	}
	return a
}
