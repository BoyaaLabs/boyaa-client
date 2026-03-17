package ethclient

import (
	"context"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/BoyaaLabs/boyaa-client/common"
	"github.com/BoyaaLabs/boyaa-client/ethereum"
	"github.com/BoyaaLabs/boyaa-client/rpc"
	"github.com/BoyaaLabs/boyaa-client/types"
)

// ============================================================
// Mock JSON-RPC infrastructure
// ============================================================

type jsonError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type jrpcReq struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type jrpcResp struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *jsonError  `json:"error,omitempty"`
}

type mockHandler struct {
	handlers map[string]func(params json.RawMessage) (interface{}, *jsonError)
}

func (m *mockHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var body json.RawMessage
	json.NewDecoder(r.Body).Decode(&body)

	trimmed := strings.TrimSpace(string(body))
	if strings.HasPrefix(trimmed, "[") {
		var reqs []jrpcReq
		json.Unmarshal(body, &reqs)
		resps := make([]jrpcResp, len(reqs))
		for i, req := range reqs {
			resps[i] = m.dispatch(req)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resps)
		return
	}
	var req jrpcReq
	json.Unmarshal(body, &req)
	resp := m.dispatch(req)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (m *mockHandler) dispatch(req jrpcReq) jrpcResp {
	h, ok := m.handlers[req.Method]
	if !ok {
		return jrpcResp{JSONRPC: "2.0", ID: req.ID, Error: &jsonError{Code: -32601, Message: "method not found: " + req.Method}}
	}
	result, jerr := h(req.Params)
	return jrpcResp{JSONRPC: "2.0", ID: req.ID, Result: result, Error: jerr}
}

func newTestClient(t *testing.T, handlers map[string]func(json.RawMessage) (interface{}, *jsonError)) *Client {
	t.Helper()
	m := &mockHandler{handlers: handlers}
	srv := httptest.NewServer(m)
	t.Cleanup(srv.Close)
	rc, err := rpc.DialContext(context.Background(), srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(rc.Close)
	return NewClient(rc)
}

// ============================================================
// Shared test data
// ============================================================

const testBlockHash = "0xd4e56740f876aef8c010b86a40d5f56745a118d0906a34e69aec8c0db1cb8fa3"

var (
	testAddr = common.HexToAddress("0x742d35Cc6634C0532925a3b844Bc9e7595f2bD68")
	testKey  = common.HexToHash("0x0000000000000000000000000000000000000000000000000000000000000001")
)

func sampleBlockJSON(fullTx bool) map[string]interface{} {
	txs := []interface{}{}
	txsRoot := "0x56e81f171bcc55a6ff8345e692c0f86e5b48e01b996cadc001622fb5e363b421"
	if fullTx {
		txs = []interface{}{sampleTxJSON(true)}
		txsRoot = "0xaaaa000000000000000000000000000000000000000000000000000000000001"
	}
	return map[string]interface{}{
		"hash":             testBlockHash,
		"parentHash":       "0x0000000000000000000000000000000000000000000000000000000000000000",
		"sha3Uncles":       "0x1dcc4de8dec75d7aab85b567b6ccd41ad312451b948a7413f0a142fd40d49347",
		"miner":            "0x0000000000000000000000000000000000000000",
		"stateRoot":        "0xd7f8974fb5ac78d9ac099b9ad5018bedc2ce0a72dad1827a1709da30580f0544",
		"transactionsRoot": txsRoot,
		"receiptsRoot":     "0x56e81f171bcc55a6ff8345e692c0f86e5b48e01b996cadc001622fb5e363b421",
		"logsBloom":        "0x" + strings.Repeat("00", 256),
		"difficulty":       "0x400000000",
		"number":           "0x1",
		"gasLimit":         "0x1388",
		"gasUsed":          "0x0",
		"timestamp":        "0x55ba4224",
		"extraData":        "0x476574682f76312e302e302f6c696e75782f676f312e342e32",
		"mixHash":          "0x0000000000000000000000000000000000000000000000000000000000000000",
		"nonce":            "0x0000000000000042",
		"baseFeePerGas":    "0x3b9aca00",
		"transactions":     txs,
		"uncles":           []interface{}{},
		"withdrawals": []interface{}{
			map[string]interface{}{
				"index":          "0x0",
				"validatorIndex": "0x1",
				"address":        "0x0000000000000000000000000000000000000001",
				"amount":         "0x100",
			},
		},
		"withdrawalsRoot": "0xbbbb000000000000000000000000000000000000000000000000000000000001",
	}
}

func sampleTxJSON(mined bool) map[string]interface{} {
	tx := map[string]interface{}{
		"hash":     "0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"type":     "0x0",
		"nonce":    "0x5",
		"to":       "0x0000000000000000000000000000000000000001",
		"gas":      "0x5208",
		"gasPrice": "0x3b9aca00",
		"value":    "0xde0b6b3a7640000",
		"input":    "0x",
		"v":        "0x1b",
		"r":        "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
		"s":        "0xfedcba0987654321fedcba0987654321fedcba0987654321fedcba0987654321",
		"from":     "0x0000000000000000000000000000000000000002",
	}
	if mined {
		tx["blockHash"] = testBlockHash
		tx["blockNumber"] = "0x1"
		tx["transactionIndex"] = "0x0"
	}
	return tx
}

func sampleReceiptJSON() map[string]interface{} {
	return map[string]interface{}{
		"type":              "0x0",
		"root":              "0x",
		"status":            "0x1",
		"cumulativeGasUsed": "0x5208",
		"logsBloom":         "0x" + strings.Repeat("00", 256),
		"logs":              []interface{}{},
		"transactionHash":   "0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		"contractAddress":   "0x0000000000000000000000000000000000000000",
		"gasUsed":           "0x5208",
		"effectiveGasPrice": "0x3b9aca00",
		"blockHash":         testBlockHash,
		"blockNumber":       "0x1",
		"transactionIndex":  "0x0",
	}
}

// ============================================================
// 1. Chain tests: ChainID, BlockNumber, NetworkID, PeerCount, SyncProgress
// ============================================================

func TestChainID(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_chainId": func(_ json.RawMessage) (interface{}, *jsonError) { return "0x1", nil },
	})
	id, err := ec.ChainID(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if id.Int64() != 1 {
		t.Fatalf("expected 1, got %d", id.Int64())
	}
}

func TestBlockNumber(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_blockNumber": func(_ json.RawMessage) (interface{}, *jsonError) { return "0x10", nil },
	})
	n, err := ec.BlockNumber(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if n != 16 {
		t.Fatalf("expected 16, got %d", n)
	}
}

func TestNetworkID(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"net_version": func(_ json.RawMessage) (interface{}, *jsonError) { return "1", nil },
	})
	id, err := ec.NetworkID(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if id.Int64() != 1 {
		t.Fatalf("expected 1, got %d", id.Int64())
	}
}

func TestPeerCount(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"net_peerCount": func(_ json.RawMessage) (interface{}, *jsonError) { return "0x19", nil },
	})
	count, err := ec.PeerCount(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if count != 25 {
		t.Fatalf("expected 25, got %d", count)
	}
}

func TestSyncProgress_NotSyncing(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_syncing": func(_ json.RawMessage) (interface{}, *jsonError) { return false, nil },
	})
	p, err := ec.SyncProgress(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if p != nil {
		t.Fatal("expected nil when not syncing")
	}
}

func TestSyncProgress_Syncing(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_syncing": func(_ json.RawMessage) (interface{}, *jsonError) {
			return map[string]interface{}{
				"startingBlock": "0x0",
				"currentBlock":  "0x100",
				"highestBlock":  "0x200",
			}, nil
		},
	})
	p, err := ec.SyncProgress(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if p == nil {
		t.Fatal("expected progress")
	}
	if p.CurrentBlock != 0x100 {
		t.Fatalf("expected 0x100, got %d", p.CurrentBlock)
	}
	if p.HighestBlock != 0x200 {
		t.Fatalf("expected 0x200, got %d", p.HighestBlock)
	}
}

// ============================================================
// 2. Block / Header tests
// ============================================================

func TestBlockByHash(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getBlockByHash": func(_ json.RawMessage) (interface{}, *jsonError) {
			return sampleBlockJSON(true), nil
		},
	})
	hash := common.HexToHash(testBlockHash)
	block, err := ec.BlockByHash(context.Background(), hash)
	if err != nil {
		t.Fatal(err)
	}
	if block.Hash() != hash {
		t.Fatalf("hash mismatch: %s", block.Hash().Hex())
	}
	if block.NumberU64() != 1 {
		t.Fatalf("expected 1, got %d", block.NumberU64())
	}
	if len(block.Transactions()) != 1 {
		t.Fatalf("expected 1 tx, got %d", len(block.Transactions()))
	}
	if len(block.Withdrawals()) != 1 {
		t.Fatalf("expected 1 withdrawal, got %d", len(block.Withdrawals()))
	}
	w := block.Withdrawals()[0]
	if w.Index != 0 || w.Validator != 1 || w.Amount != 0x100 {
		t.Fatalf("withdrawal mismatch: %+v", w)
	}
}

func TestBlockByNumber(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getBlockByNumber": func(_ json.RawMessage) (interface{}, *jsonError) {
			return sampleBlockJSON(true), nil
		},
	})
	block, err := ec.BlockByNumber(context.Background(), big.NewInt(1))
	if err != nil {
		t.Fatal(err)
	}
	if block.NumberU64() != 1 {
		t.Fatalf("expected 1, got %d", block.NumberU64())
	}
	if block.GasLimit() != 0x1388 {
		t.Fatalf("expected 0x1388, got %d", block.GasLimit())
	}
}

func TestBlockByNumber_Latest(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getBlockByNumber": func(_ json.RawMessage) (interface{}, *jsonError) {
			return sampleBlockJSON(true), nil
		},
	})
	block, err := ec.BlockByNumber(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if block == nil {
		t.Fatal("expected block")
	}
}

func TestHeaderByHash(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getBlockByHash": func(_ json.RawMessage) (interface{}, *jsonError) {
			return sampleBlockJSON(false), nil
		},
	})
	header, err := ec.HeaderByHash(context.Background(), common.HexToHash(testBlockHash))
	if err != nil {
		t.Fatal(err)
	}
	if header.Number.Int64() != 1 {
		t.Fatalf("expected 1, got %d", header.Number.Int64())
	}
	if header.BaseFee == nil || header.BaseFee.Int64() != 0x3b9aca00 {
		t.Fatalf("unexpected base fee: %v", header.BaseFee)
	}
}

func TestHeaderByNumber(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getBlockByNumber": func(_ json.RawMessage) (interface{}, *jsonError) {
			return sampleBlockJSON(false), nil
		},
	})
	header, err := ec.HeaderByNumber(context.Background(), big.NewInt(1))
	if err != nil {
		t.Fatal(err)
	}
	if header.GasLimit != 0x1388 {
		t.Fatalf("expected 0x1388, got %d", header.GasLimit)
	}
	if header.Time != 0x55ba4224 {
		t.Fatalf("expected 0x55ba4224, got %d", header.Time)
	}
}

func TestHeaderByNumber_NotFound(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getBlockByNumber": func(_ json.RawMessage) (interface{}, *jsonError) { return nil, nil },
	})
	_, err := ec.HeaderByNumber(context.Background(), big.NewInt(999999))
	if err != ethereum.NotFound {
		t.Fatalf("expected NotFound, got %v", err)
	}
}

func TestHeaderWithNewFields(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getBlockByNumber": func(_ json.RawMessage) (interface{}, *jsonError) {
			b := sampleBlockJSON(false)
			b["requestsHash"] = "0xe3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
			b["slotNumber"] = "0x42"
			return b, nil
		},
	})
	header, err := ec.HeaderByNumber(context.Background(), big.NewInt(1))
	if err != nil {
		t.Fatal(err)
	}
	if header.RequestsHash == nil {
		t.Fatal("expected RequestsHash")
	}
	expected := common.HexToHash("0xe3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855")
	if *header.RequestsHash != expected {
		t.Fatalf("unexpected requests hash: %s", header.RequestsHash.Hex())
	}
	if header.SlotNumber == nil || *header.SlotNumber != 0x42 {
		t.Fatalf("unexpected slot number: %v", header.SlotNumber)
	}
}

func TestBlockReceipts(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getBlockReceipts": func(_ json.RawMessage) (interface{}, *jsonError) {
			return []interface{}{sampleReceiptJSON()}, nil
		},
	})
	bn := rpc.BlockNumber(1)
	receipts, err := ec.BlockReceipts(context.Background(), rpc.BlockNumberOrHash{BlockNumber: &bn})
	if err != nil {
		t.Fatal(err)
	}
	if len(receipts) != 1 {
		t.Fatalf("expected 1, got %d", len(receipts))
	}
	if receipts[0].Status != 1 {
		t.Fatalf("expected status 1, got %d", receipts[0].Status)
	}
	if receipts[0].GasUsed != 0x5208 {
		t.Fatalf("expected 0x5208, got %d", receipts[0].GasUsed)
	}
}

func TestBlockReceipts_NotFound(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getBlockReceipts": func(_ json.RawMessage) (interface{}, *jsonError) { return nil, nil },
	})
	bn := rpc.BlockNumber(999999)
	_, err := ec.BlockReceipts(context.Background(), rpc.BlockNumberOrHash{BlockNumber: &bn})
	if err != ethereum.NotFound {
		t.Fatalf("expected NotFound, got %v", err)
	}
}

// ============================================================
// 3. Transaction tests
// ============================================================

func TestTransactionByHash_Mined(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getTransactionByHash": func(_ json.RawMessage) (interface{}, *jsonError) {
			return sampleTxJSON(true), nil
		},
	})
	hash := common.HexToHash("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	tx, isPending, err := ec.TransactionByHash(context.Background(), hash)
	if err != nil {
		t.Fatal(err)
	}
	if isPending {
		t.Fatal("expected mined")
	}
	if tx.Hash() != hash {
		t.Fatalf("hash mismatch: %s", tx.Hash().Hex())
	}
	if tx.Nonce() != 5 {
		t.Fatalf("expected 5, got %d", tx.Nonce())
	}
	if tx.Gas() != 0x5208 {
		t.Fatalf("expected 0x5208, got %d", tx.Gas())
	}
	if tx.Value().Cmp(big.NewInt(0xde0b6b3a7640000)) != 0 {
		t.Fatalf("unexpected value: %s", tx.Value())
	}
	if tx.To() == nil || *tx.To() != common.HexToAddress("0x0000000000000000000000000000000000000001") {
		t.Fatalf("unexpected to: %v", tx.To())
	}
}

func TestTransactionByHash_Pending(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getTransactionByHash": func(_ json.RawMessage) (interface{}, *jsonError) {
			return sampleTxJSON(false), nil
		},
	})
	hash := common.HexToHash("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	_, isPending, err := ec.TransactionByHash(context.Background(), hash)
	if err != nil {
		t.Fatal(err)
	}
	if !isPending {
		t.Fatal("expected pending")
	}
}

func TestTransactionByHash_NotFound(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getTransactionByHash": func(_ json.RawMessage) (interface{}, *jsonError) { return nil, nil },
	})
	_, _, err := ec.TransactionByHash(context.Background(), common.Hash{})
	if err != ethereum.NotFound {
		t.Fatalf("expected NotFound, got %v", err)
	}
}

func TestTransactionByHash_DynamicFee(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getTransactionByHash": func(_ json.RawMessage) (interface{}, *jsonError) {
			return map[string]interface{}{
				"hash": "0xcccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
				"type": "0x2", "nonce": "0xa",
				"to": "0x0000000000000000000000000000000000000001", "gas": "0x7530",
				"maxFeePerGas": "0x77359400", "maxPriorityFeePerGas": "0x3b9aca00",
				"value": "0x0", "input": "0x", "chainId": "0x1",
				"v": "0x0",
				"r": "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
				"s": "0xfedcba0987654321fedcba0987654321fedcba0987654321fedcba0987654321",
				"from": "0x0000000000000000000000000000000000000002",
				"blockHash": testBlockHash, "blockNumber": "0x10",
			}, nil
		},
	})
	tx, _, err := ec.TransactionByHash(context.Background(), common.HexToHash("0xcccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"))
	if err != nil {
		t.Fatal(err)
	}
	if tx.Type() != 0x02 {
		t.Fatalf("expected type 2, got %d", tx.Type())
	}
	if tx.GasFeeCap().Int64() != 2000000000 {
		t.Fatalf("expected 2000000000, got %d", tx.GasFeeCap().Int64())
	}
	if tx.GasTipCap().Int64() != 1000000000 {
		t.Fatalf("expected 1000000000, got %d", tx.GasTipCap().Int64())
	}
	if tx.ChainId().Int64() != 1 {
		t.Fatalf("expected 1, got %d", tx.ChainId().Int64())
	}
}

func TestTransactionByHash_BlobTx(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getTransactionByHash": func(_ json.RawMessage) (interface{}, *jsonError) {
			return map[string]interface{}{
				"hash": "0xdd00000000000000000000000000000000000000000000000000000000000001",
				"type": "0x3", "nonce": "0x1",
				"to": "0x0000000000000000000000000000000000000001", "gas": "0x5208",
				"maxFeePerGas": "0x77359400", "maxPriorityFeePerGas": "0x3b9aca00",
				"maxFeePerBlobGas": "0x100",
				"value": "0x0", "input": "0x", "chainId": "0x1",
				"blobVersionedHashes": []interface{}{"0x0100000000000000000000000000000000000000000000000000000000000001"},
				"v": "0x0",
				"r": "0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef",
				"s": "0xfedcba0987654321fedcba0987654321fedcba0987654321fedcba0987654321",
				"from": "0x0000000000000000000000000000000000000003",
				"blockHash": testBlockHash, "blockNumber": "0x20",
			}, nil
		},
	})
	tx, _, err := ec.TransactionByHash(context.Background(), common.HexToHash("0xdd00000000000000000000000000000000000000000000000000000000000001"))
	if err != nil {
		t.Fatal(err)
	}
	if tx.Type() != 0x03 {
		t.Fatalf("expected type 3, got %d", tx.Type())
	}
	if bfc := tx.BlobGasFeeCap(); bfc == nil || bfc.Int64() != 0x100 {
		t.Fatalf("unexpected blob fee cap: %v", bfc)
	}
	if bh := tx.BlobHashes(); len(bh) != 1 {
		t.Fatalf("expected 1 blob hash, got %d", len(bh))
	}
}

func TestTransactionSender_Cached(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getTransactionByHash": func(_ json.RawMessage) (interface{}, *jsonError) {
			return sampleTxJSON(true), nil
		},
	})
	hash := common.HexToHash("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	blockHash := common.HexToHash(testBlockHash)
	tx, _, err := ec.TransactionByHash(context.Background(), hash)
	if err != nil {
		t.Fatal(err)
	}
	sender, err := ec.TransactionSender(context.Background(), tx, blockHash, 0)
	if err != nil {
		t.Fatal(err)
	}
	expected := common.HexToAddress("0x0000000000000000000000000000000000000002")
	if sender != expected {
		t.Fatalf("expected %s, got %s", expected.Hex(), sender.Hex())
	}
}

func TestTransactionSender_Uncached(t *testing.T) {
	txHash := "0xbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getTransactionByBlockHashAndIndex": func(_ json.RawMessage) (interface{}, *jsonError) {
			return map[string]interface{}{
				"hash": txHash,
				"from": "0x0000000000000000000000000000000000000099",
			}, nil
		},
	})
	// Create a transaction without from to avoid cached sender
	tx := &types.Transaction{}
	rawTx := `{"hash":"` + txHash + `","type":"0x0","nonce":"0x0","gas":"0x5208","gasPrice":"0x1","value":"0x0","input":"0x","to":"0x0000000000000000000000000000000000000001","v":"0x1b","r":"0x1","s":"0x1"}`
	if err := json.Unmarshal([]byte(rawTx), tx); err != nil {
		t.Fatal(err)
	}
	blockHash := common.HexToHash(testBlockHash)
	sender, err := ec.TransactionSender(context.Background(), tx, blockHash, 0)
	if err != nil {
		t.Fatal(err)
	}
	expected := common.HexToAddress("0x0000000000000000000000000000000000000099")
	if sender != expected {
		t.Fatalf("expected %s, got %s", expected.Hex(), sender.Hex())
	}
}

func TestTransactionCount(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getBlockTransactionCountByHash": func(_ json.RawMessage) (interface{}, *jsonError) { return "0x5", nil },
	})
	count, err := ec.TransactionCount(context.Background(), common.HexToHash(testBlockHash))
	if err != nil {
		t.Fatal(err)
	}
	if count != 5 {
		t.Fatalf("expected 5, got %d", count)
	}
}

func TestTransactionInBlock(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getTransactionByBlockHashAndIndex": func(_ json.RawMessage) (interface{}, *jsonError) {
			return sampleTxJSON(true), nil
		},
	})
	tx, err := ec.TransactionInBlock(context.Background(), common.HexToHash(testBlockHash), 0)
	if err != nil {
		t.Fatal(err)
	}
	if tx.Nonce() != 5 {
		t.Fatalf("expected 5, got %d", tx.Nonce())
	}
}

func TestTransactionReceipt(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getTransactionReceipt": func(_ json.RawMessage) (interface{}, *jsonError) {
			return sampleReceiptJSON(), nil
		},
	})
	r, err := ec.TransactionReceipt(context.Background(), common.HexToHash("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"))
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != 1 {
		t.Fatalf("expected 1, got %d", r.Status)
	}
	if r.GasUsed != 0x5208 {
		t.Fatalf("expected 0x5208, got %d", r.GasUsed)
	}
	if r.BlockNumber.Int64() != 1 {
		t.Fatalf("expected 1, got %d", r.BlockNumber.Int64())
	}
}

func TestTransactionReceipt_NotFound(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getTransactionReceipt": func(_ json.RawMessage) (interface{}, *jsonError) { return nil, nil },
	})
	_, err := ec.TransactionReceipt(context.Background(), common.Hash{})
	if err != ethereum.NotFound {
		t.Fatalf("expected NotFound, got %v", err)
	}
}

// ============================================================
// 4. State tests
// ============================================================

func TestBalanceAt(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getBalance": func(_ json.RawMessage) (interface{}, *jsonError) { return "0xde0b6b3a7640000", nil },
	})
	bal, err := ec.BalanceAt(context.Background(), testAddr, nil)
	if err != nil {
		t.Fatal(err)
	}
	if bal.Cmp(big.NewInt(0xde0b6b3a7640000)) != 0 {
		t.Fatalf("unexpected: %s", bal)
	}
}

func TestBalanceAtHash(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getBalance": func(_ json.RawMessage) (interface{}, *jsonError) { return "0x100", nil },
	})
	bal, err := ec.BalanceAtHash(context.Background(), testAddr, common.HexToHash(testBlockHash))
	if err != nil {
		t.Fatal(err)
	}
	if bal.Int64() != 0x100 {
		t.Fatalf("expected 0x100, got %d", bal.Int64())
	}
}

func TestStorageAt(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getStorageAt": func(_ json.RawMessage) (interface{}, *jsonError) {
			return "0x000000000000000000000000000000000000000000000000000000000000002a", nil
		},
	})
	val, err := ec.StorageAt(context.Background(), testAddr, testKey, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(val) != 32 || val[31] != 0x2a {
		t.Fatalf("unexpected: %x", val)
	}
}

func TestStorageAtHash(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getStorageAt": func(_ json.RawMessage) (interface{}, *jsonError) {
			return "0x0000000000000000000000000000000000000000000000000000000000000001", nil
		},
	})
	val, err := ec.StorageAtHash(context.Background(), testAddr, testKey, common.HexToHash(testBlockHash))
	if err != nil {
		t.Fatal(err)
	}
	if val[31] != 1 {
		t.Fatalf("expected 1, got %x", val[31])
	}
}

func TestCodeAt(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getCode": func(_ json.RawMessage) (interface{}, *jsonError) { return "0x6080604052", nil },
	})
	code, err := ec.CodeAt(context.Background(), testAddr, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != 5 {
		t.Fatalf("expected 5 bytes, got %d", len(code))
	}
}

func TestCodeAtHash(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getCode": func(_ json.RawMessage) (interface{}, *jsonError) { return "0x6080604052", nil },
	})
	code, err := ec.CodeAtHash(context.Background(), testAddr, common.HexToHash(testBlockHash))
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != 5 {
		t.Fatalf("expected 5 bytes, got %d", len(code))
	}
}

func TestNonceAt(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getTransactionCount": func(_ json.RawMessage) (interface{}, *jsonError) { return "0xa", nil },
	})
	nonce, err := ec.NonceAt(context.Background(), testAddr, nil)
	if err != nil {
		t.Fatal(err)
	}
	if nonce != 10 {
		t.Fatalf("expected 10, got %d", nonce)
	}
}

func TestNonceAtHash(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getTransactionCount": func(_ json.RawMessage) (interface{}, *jsonError) { return "0xf", nil },
	})
	nonce, err := ec.NonceAtHash(context.Background(), testAddr, common.HexToHash(testBlockHash))
	if err != nil {
		t.Fatal(err)
	}
	if nonce != 15 {
		t.Fatalf("expected 15, got %d", nonce)
	}
}

// ============================================================
// 5. Pending state tests
// ============================================================

func TestPendingBalanceAt(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getBalance": func(_ json.RawMessage) (interface{}, *jsonError) { return "0x200", nil },
	})
	bal, err := ec.PendingBalanceAt(context.Background(), testAddr)
	if err != nil {
		t.Fatal(err)
	}
	if bal.Int64() != 0x200 {
		t.Fatalf("expected 0x200, got %d", bal.Int64())
	}
}

func TestPendingStorageAt(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getStorageAt": func(_ json.RawMessage) (interface{}, *jsonError) {
			return "0x0000000000000000000000000000000000000000000000000000000000000042", nil
		},
	})
	val, err := ec.PendingStorageAt(context.Background(), testAddr, testKey)
	if err != nil {
		t.Fatal(err)
	}
	if val[31] != 0x42 {
		t.Fatalf("expected 0x42, got %x", val[31])
	}
}

func TestPendingCodeAt(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getCode": func(_ json.RawMessage) (interface{}, *jsonError) { return "0x60806040", nil },
	})
	code, err := ec.PendingCodeAt(context.Background(), testAddr)
	if err != nil {
		t.Fatal(err)
	}
	if len(code) != 4 {
		t.Fatalf("expected 4 bytes, got %d", len(code))
	}
}

func TestPendingNonceAt(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getTransactionCount": func(_ json.RawMessage) (interface{}, *jsonError) { return "0x7", nil },
	})
	nonce, err := ec.PendingNonceAt(context.Background(), testAddr)
	if err != nil {
		t.Fatal(err)
	}
	if nonce != 7 {
		t.Fatalf("expected 7, got %d", nonce)
	}
}

func TestPendingTransactionCount(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getBlockTransactionCountByNumber": func(_ json.RawMessage) (interface{}, *jsonError) { return "0x3", nil },
	})
	count, err := ec.PendingTransactionCount(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if count != 3 {
		t.Fatalf("expected 3, got %d", count)
	}
}

// ============================================================
// 6. Call / Contract tests
// ============================================================

var testCallMsg = ethereum.CallMsg{
	From: testAddr, To: &testAddr,
	Gas: 21000, Value: big.NewInt(0), Data: []byte{0x01, 0x02},
}

func TestCallContract(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_call": func(_ json.RawMessage) (interface{}, *jsonError) { return "0xdeadbeef", nil },
	})
	result, err := ec.CallContract(context.Background(), testCallMsg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 4 || result[0] != 0xde {
		t.Fatalf("unexpected: %x", result)
	}
}

func TestCallContractAtHash(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_call": func(_ json.RawMessage) (interface{}, *jsonError) { return "0xabcd", nil },
	})
	result, err := ec.CallContractAtHash(context.Background(), testCallMsg, common.HexToHash(testBlockHash))
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 2 {
		t.Fatalf("expected 2 bytes, got %d", len(result))
	}
}

func TestPendingCallContract(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_call": func(_ json.RawMessage) (interface{}, *jsonError) { return "0x1234", nil },
	})
	result, err := ec.PendingCallContract(context.Background(), testCallMsg)
	if err != nil {
		t.Fatal(err)
	}
	if len(result) != 2 {
		t.Fatalf("expected 2 bytes, got %d", len(result))
	}
}

// ============================================================
// 7. Gas / Fee tests
// ============================================================

func TestSuggestGasPrice(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_gasPrice": func(_ json.RawMessage) (interface{}, *jsonError) { return "0x3b9aca00", nil },
	})
	price, err := ec.SuggestGasPrice(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if price.Int64() != 1000000000 {
		t.Fatalf("expected 1000000000, got %d", price.Int64())
	}
}

func TestSuggestGasTipCap(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_maxPriorityFeePerGas": func(_ json.RawMessage) (interface{}, *jsonError) { return "0x77359400", nil },
	})
	tip, err := ec.SuggestGasTipCap(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if tip.Int64() != 2000000000 {
		t.Fatalf("expected 2000000000, got %d", tip.Int64())
	}
}

func TestBlobBaseFee(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_blobBaseFee": func(_ json.RawMessage) (interface{}, *jsonError) { return "0x1", nil },
	})
	fee, err := ec.BlobBaseFee(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if fee.Int64() != 1 {
		t.Fatalf("expected 1, got %d", fee.Int64())
	}
}

func TestFeeHistory(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_feeHistory": func(_ json.RawMessage) (interface{}, *jsonError) {
			return map[string]interface{}{
				"oldestBlock":   "0x1",
				"reward":        []interface{}{[]interface{}{"0x3b9aca00", "0x77359400"}},
				"baseFeePerGas": []interface{}{"0x3b9aca00", "0x3b9aca01"},
				"gasUsedRatio":  []interface{}{0.5},
			}, nil
		},
	})
	fh, err := ec.FeeHistory(context.Background(), 1, big.NewInt(10), []float64{25, 75})
	if err != nil {
		t.Fatal(err)
	}
	if fh.OldestBlock.Int64() != 1 {
		t.Fatalf("expected 1, got %d", fh.OldestBlock.Int64())
	}
	if len(fh.Reward) != 1 || len(fh.Reward[0]) != 2 {
		t.Fatalf("unexpected reward: %v", fh.Reward)
	}
	if fh.Reward[0][0].Int64() != 1000000000 {
		t.Fatalf("unexpected reward[0][0]: %s", fh.Reward[0][0])
	}
	if len(fh.BaseFee) != 2 {
		t.Fatalf("expected 2 base fees, got %d", len(fh.BaseFee))
	}
	if len(fh.GasUsedRatio) != 1 || fh.GasUsedRatio[0] != 0.5 {
		t.Fatalf("unexpected ratio: %v", fh.GasUsedRatio)
	}
}

func TestEstimateGas(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_estimateGas": func(_ json.RawMessage) (interface{}, *jsonError) { return "0x5208", nil },
	})
	gas, err := ec.EstimateGas(context.Background(), testCallMsg)
	if err != nil {
		t.Fatal(err)
	}
	if gas != 21000 {
		t.Fatalf("expected 21000, got %d", gas)
	}
}

func TestEstimateGasAtBlock(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_estimateGas": func(_ json.RawMessage) (interface{}, *jsonError) { return "0x5208", nil },
	})
	gas, err := ec.EstimateGasAtBlock(context.Background(), testCallMsg, big.NewInt(100))
	if err != nil {
		t.Fatal(err)
	}
	if gas != 21000 {
		t.Fatalf("expected 21000, got %d", gas)
	}
}

func TestEstimateGasAtBlockHash(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_estimateGas": func(_ json.RawMessage) (interface{}, *jsonError) { return "0x7530", nil },
	})
	gas, err := ec.EstimateGasAtBlockHash(context.Background(), testCallMsg, common.HexToHash(testBlockHash))
	if err != nil {
		t.Fatal(err)
	}
	if gas != 30000 {
		t.Fatalf("expected 30000, got %d", gas)
	}
}

// ============================================================
// 8. Log tests
// ============================================================

func TestFilterLogs(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getLogs": func(_ json.RawMessage) (interface{}, *jsonError) {
			return []interface{}{
				map[string]interface{}{
					"address":          "0x0000000000000000000000000000000000000001",
					"topics":           []interface{}{"0x0000000000000000000000000000000000000000000000000000000000000001"},
					"data":             "0xabcd",
					"blockNumber":      "0x1",
					"transactionHash":  "0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
					"transactionIndex": "0x0",
					"blockHash":        testBlockHash,
					"logIndex":         "0x0",
					"removed":          false,
				},
			}, nil
		},
	})
	logs, err := ec.FilterLogs(context.Background(), ethereum.FilterQuery{
		FromBlock: big.NewInt(0),
		ToBlock:   big.NewInt(100),
		Addresses: []common.Address{common.HexToAddress("0x0000000000000000000000000000000000000001")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 {
		t.Fatalf("expected 1 log, got %d", len(logs))
	}
	if logs[0].BlockNumber != 1 {
		t.Fatalf("expected 1, got %d", logs[0].BlockNumber)
	}
	if len(logs[0].Data) != 2 {
		t.Fatalf("expected 2 bytes, got %d", len(logs[0].Data))
	}
	if logs[0].Address != common.HexToAddress("0x0000000000000000000000000000000000000001") {
		t.Fatalf("unexpected address: %s", logs[0].Address.Hex())
	}
}

func TestFilterLogs_ByBlockHash(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getLogs": func(_ json.RawMessage) (interface{}, *jsonError) { return []interface{}{}, nil },
	})
	bh := common.HexToHash(testBlockHash)
	logs, err := ec.FilterLogs(context.Background(), ethereum.FilterQuery{BlockHash: &bh})
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 0 {
		t.Fatalf("expected 0, got %d", len(logs))
	}
}

func TestFilterLogs_InvalidQuery(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getLogs": func(_ json.RawMessage) (interface{}, *jsonError) { return nil, nil },
	})
	bh := common.HexToHash(testBlockHash)
	_, err := ec.FilterLogs(context.Background(), ethereum.FilterQuery{
		BlockHash: &bh,
		FromBlock: big.NewInt(0),
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================
// 9. Block accessor tests
// ============================================================

func TestBlockAccessors(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getBlockByNumber": func(_ json.RawMessage) (interface{}, *jsonError) {
			return sampleBlockJSON(true), nil
		},
	})
	block, err := ec.BlockByNumber(context.Background(), big.NewInt(1))
	if err != nil {
		t.Fatal(err)
	}
	if block.Difficulty().Int64() != 0x400000000 {
		t.Fatalf("unexpected difficulty: %s", block.Difficulty())
	}
	if block.BaseFee().Int64() != 0x3b9aca00 {
		t.Fatalf("unexpected base fee: %s", block.BaseFee())
	}
	if block.Time() != 0x55ba4224 {
		t.Fatalf("unexpected time: %d", block.Time())
	}
	if block.Coinbase() != (common.Address{}) {
		t.Fatalf("unexpected coinbase: %s", block.Coinbase().Hex())
	}
	if body := block.Body(); body == nil || len(body.Transactions) != 1 {
		t.Fatal("unexpected body")
	}
	txHash := common.HexToHash("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	if tx := block.Transaction(txHash); tx == nil || tx.Hash() != txHash {
		t.Fatal("expected tx in block")
	}
	if tx := block.Transaction(common.Hash{}); tx != nil {
		t.Fatal("expected nil for missing tx")
	}
}

// ============================================================
// 10. RPC error propagation test
// ============================================================

func TestRPCError(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_blockNumber": func(_ json.RawMessage) (interface{}, *jsonError) {
			return nil, &jsonError{Code: -32000, Message: "server error"}
		},
	})
	_, err := ec.BlockNumber(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "server error") {
		t.Fatalf("unexpected error: %v", err)
	}
}

// ============================================================
// 11. Receipt with logs test
// ============================================================

func TestTransactionReceipt_WithLogs(t *testing.T) {
	ec := newTestClient(t, map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_getTransactionReceipt": func(_ json.RawMessage) (interface{}, *jsonError) {
			receipt := sampleReceiptJSON()
			receipt["logs"] = []interface{}{
				map[string]interface{}{
					"address":          "0x0000000000000000000000000000000000000001",
					"topics":           []interface{}{"0x0000000000000000000000000000000000000000000000000000000000000001"},
					"data":             "0xaabb",
					"blockNumber":      "0x1",
					"transactionHash":  "0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
					"transactionIndex": "0x0",
					"blockHash":        testBlockHash,
					"logIndex":         "0x0",
					"removed":          false,
				},
			}
			return receipt, nil
		},
	})
	r, err := ec.TransactionReceipt(context.Background(), common.HexToHash("0xaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"))
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Logs) != 1 {
		t.Fatalf("expected 1 log, got %d", len(r.Logs))
	}
	if len(r.Logs[0].Data) != 2 {
		t.Fatalf("expected 2 bytes data, got %d", len(r.Logs[0].Data))
	}
	if r.Logs[0].Topics[0] != common.HexToHash("0x0000000000000000000000000000000000000000000000000000000000000001") {
		t.Fatalf("unexpected topic: %s", r.Logs[0].Topics[0].Hex())
	}
}

// ============================================================
// 12. Dial / Close test
// ============================================================

func TestDialAndClose(t *testing.T) {
	m := &mockHandler{handlers: map[string]func(json.RawMessage) (interface{}, *jsonError){
		"eth_blockNumber": func(_ json.RawMessage) (interface{}, *jsonError) { return "0x1", nil },
	}}
	srv := httptest.NewServer(m)
	defer srv.Close()

	ec, err := Dial(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	n, err := ec.BlockNumber(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("expected 1, got %d", n)
	}
	ec.Close()
}

// Suppress unused import warning for types package
var _ = types.EmptyTxsHash
