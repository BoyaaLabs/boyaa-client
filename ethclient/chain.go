package ethclient

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"

	"github.com/BoyaaLabs/boyaa-client/ethereum"
	"github.com/BoyaaLabs/boyaa-client/hexutil"
	"github.com/BoyaaLabs/boyaa-client/rpc"
)

// ChainID retrieves the current chain ID for transaction replay protection.
func (ec *Client) ChainID(ctx context.Context) (*big.Int, error) {
	var result hexutil.Big
	err := ec.c.CallContext(ctx, &result, "eth_chainId")
	if err != nil {
		return nil, err
	}
	return (*big.Int)(&result), err
}

// BlockNumber returns the most recent block number.
func (ec *Client) BlockNumber(ctx context.Context) (uint64, error) {
	var result hexutil.Uint64
	err := ec.c.CallContext(ctx, &result, "eth_blockNumber")
	return uint64(result), err
}

// NetworkID returns the network ID for this client.
func (ec *Client) NetworkID(ctx context.Context) (*big.Int, error) {
	version := new(big.Int)
	var ver string
	if err := ec.c.CallContext(ctx, &ver, "net_version"); err != nil {
		return nil, err
	}
	if _, ok := version.SetString(ver, 0); !ok {
		return nil, fmt.Errorf("invalid net_version result %q", ver)
	}
	return version, nil
}

// PeerCount returns the number of p2p peers as reported by the net_peerCount method.
func (ec *Client) PeerCount(ctx context.Context) (uint64, error) {
	var result hexutil.Uint64
	err := ec.c.CallContext(ctx, &result, "net_peerCount")
	return uint64(result), err
}

// rpcProgress is a copy of SyncProgress with hex-encoded fields.
type rpcProgress struct {
	StartingBlock hexutil.Uint64
	CurrentBlock  hexutil.Uint64
	HighestBlock  hexutil.Uint64

	PulledStates hexutil.Uint64
	KnownStates  hexutil.Uint64

	SyncedAccounts        hexutil.Uint64
	SyncedAccountBytes    hexutil.Uint64
	SyncedBytecodes       hexutil.Uint64
	SyncedBytecodeBytes   hexutil.Uint64
	SyncedStorage         hexutil.Uint64
	SyncedStorageBytes    hexutil.Uint64
	HealedTrienodes       hexutil.Uint64
	HealedTrienodeBytes   hexutil.Uint64
	HealedBytecodes       hexutil.Uint64
	HealedBytecodeBytes   hexutil.Uint64
	HealingTrienodes      hexutil.Uint64
	HealingBytecode       hexutil.Uint64
	TxIndexFinishedBlocks hexutil.Uint64
	TxIndexRemainingBlocks hexutil.Uint64
	StateIndexRemaining   hexutil.Uint64
}

func (p *rpcProgress) toSyncProgress() *ethereum.SyncProgress {
	if p == nil {
		return nil
	}
	return &ethereum.SyncProgress{
		StartingBlock:           uint64(p.StartingBlock),
		CurrentBlock:            uint64(p.CurrentBlock),
		HighestBlock:           uint64(p.HighestBlock),
		PulledStates:            uint64(p.PulledStates),
		KnownStates:             uint64(p.KnownStates),
		SyncedAccounts:          uint64(p.SyncedAccounts),
		SyncedAccountBytes:      uint64(p.SyncedAccountBytes),
		SyncedBytecodes:         uint64(p.SyncedBytecodes),
		SyncedBytecodeBytes:     uint64(p.SyncedBytecodeBytes),
		SyncedStorage:           uint64(p.SyncedStorage),
		SyncedStorageBytes:      uint64(p.SyncedStorageBytes),
		HealedTrienodes:         uint64(p.HealedTrienodes),
		HealedTrienodeBytes:     uint64(p.HealedTrienodeBytes),
		HealedBytecodes:         uint64(p.HealedBytecodes),
		HealedBytecodeBytes:     uint64(p.HealedBytecodeBytes),
		HealingTrienodes:        uint64(p.HealingTrienodes),
		HealingBytecode:         uint64(p.HealingBytecode),
		TxIndexFinishedBlocks:   uint64(p.TxIndexFinishedBlocks),
		TxIndexRemainingBlocks:  uint64(p.TxIndexRemainingBlocks),
		StateIndexRemaining:     uint64(p.StateIndexRemaining),
	}
}

// SyncProgress retrieves the current progress of the sync algorithm. If there's
// no sync currently running, it returns nil.
func (ec *Client) SyncProgress(ctx context.Context) (*ethereum.SyncProgress, error) {
	var raw json.RawMessage
	if err := ec.c.CallContext(ctx, &raw, "eth_syncing"); err != nil {
		return nil, err
	}
	var syncing bool
	if err := json.Unmarshal(raw, &syncing); err == nil {
		return nil, nil // Not syncing (always false)
	}
	var p *rpcProgress
	if err := json.Unmarshal(raw, &p); err != nil {
		return nil, err
	}
	return p.toSyncProgress(), nil
}

func toBlockNumArg(number *big.Int) string {
	if number == nil {
		return "latest"
	}
	if number.Sign() >= 0 {
		return hexutil.EncodeBig(number)
	}
	if number.IsInt64() {
		return rpc.BlockNumber(number.Int64()).String()
	}
	return fmt.Sprintf("<invalid %d>", number)
}
