package ethclient

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/BoyaaLabs/boyaa-client/common"
	"github.com/BoyaaLabs/boyaa-client/ethereum"
	"github.com/BoyaaLabs/boyaa-client/hexutil"
	"github.com/BoyaaLabs/boyaa-client/types"
)

type rpcTransaction struct {
	Tx   *types.Transaction `json:"-"`
	From *common.Address   `json:"from,omitempty"`
	BlockHash *common.Hash `json:"blockHash,omitempty"`
	BlockNumber *string    `json:"blockNumber,omitempty"`
}

func (tx *rpcTransaction) UnmarshalJSON(msg []byte) error {
	tx.Tx = &types.Transaction{}
	if err := json.Unmarshal(msg, tx.Tx); err != nil {
		return err
	}
	// Extract from/blockHash/blockNumber for cache
	var extra struct {
		From        *common.Address `json:"from,omitempty"`
		BlockHash   *common.Hash    `json:"blockHash,omitempty"`
		BlockNumber *string        `json:"blockNumber,omitempty"`
	}
	_ = json.Unmarshal(msg, &extra)
	tx.From = extra.From
	tx.BlockHash = extra.BlockHash
	tx.BlockNumber = extra.BlockNumber
	return nil
}

// TransactionByHash returns the transaction with the given hash.
func (ec *Client) TransactionByHash(ctx context.Context, hash common.Hash) (tx *types.Transaction, isPending bool, err error) {
	var json *rpcTransaction
	err = ec.c.CallContext(ctx, &json, "eth_getTransactionByHash", hash)
	if err != nil {
		return nil, false, err
	}
	if json == nil || json.Tx == nil {
		return nil, false, ethereum.NotFound
	}
	if _, r, _ := json.Tx.RawSignatureValues(); r == nil {
		return nil, false, errors.New("server returned transaction without signature")
	}
	if json.From != nil && json.BlockHash != nil {
		json.Tx.SetCachedSender(*json.BlockHash, *json.From)
	}
	return json.Tx, json.BlockNumber == nil, nil
}

// TransactionSender returns the sender address of the given transaction.
func (ec *Client) TransactionSender(ctx context.Context, tx *types.Transaction, block common.Hash, index uint) (common.Address, error) {
	if addr, ok := tx.CachedSender(block); ok {
		return addr, nil
	}
	var meta struct {
		Hash common.Hash
		From common.Address
	}
	if err := ec.c.CallContext(ctx, &meta, "eth_getTransactionByBlockHashAndIndex", block, hexutil.Uint64(index)); err != nil {
		return common.Address{}, err
	}
	if meta.Hash == (common.Hash{}) || meta.Hash != tx.Hash() {
		return common.Address{}, errors.New("wrong inclusion block/index")
	}
	return meta.From, nil
}

// TransactionCount returns the total number of transactions in the given block.
func (ec *Client) TransactionCount(ctx context.Context, blockHash common.Hash) (uint, error) {
	var num hexutil.Uint
	err := ec.c.CallContext(ctx, &num, "eth_getBlockTransactionCountByHash", blockHash)
	return uint(num), err
}

// TransactionInBlock returns a single transaction at index in the given block.
func (ec *Client) TransactionInBlock(ctx context.Context, blockHash common.Hash, index uint) (*types.Transaction, error) {
	var json *rpcTransaction
	err := ec.c.CallContext(ctx, &json, "eth_getTransactionByBlockHashAndIndex", blockHash, hexutil.Uint64(index))
	if err != nil {
		return nil, err
	}
	if json == nil || json.Tx == nil {
		return nil, ethereum.NotFound
	}
	if _, r, _ := json.Tx.RawSignatureValues(); r == nil {
		return nil, errors.New("server returned transaction without signature")
	}
	if json.From != nil && json.BlockHash != nil {
		json.Tx.SetCachedSender(*json.BlockHash, *json.From)
	}
	return json.Tx, err
}

// TransactionReceipt returns the receipt of a transaction by transaction hash.
func (ec *Client) TransactionReceipt(ctx context.Context, txHash common.Hash) (*types.Receipt, error) {
	var r *types.Receipt
	err := ec.c.CallContext(ctx, &r, "eth_getTransactionReceipt", txHash)
	if err == nil && r == nil {
		return nil, ethereum.NotFound
	}
	return r, err
}

func setSenderFromServer(tx *types.Transaction, addr common.Address, block common.Hash) {
	tx.SetCachedSender(block, addr)
}
