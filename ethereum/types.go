package ethereum

import (
	"errors"
	"math/big"

	"github.com/BoyaaLabs/boyaa-client/common"
	"github.com/BoyaaLabs/boyaa-client/types"
)

// NotFound is returned when a requested entity is not found.
var NotFound = errors.New("not found")

// SyncProgress gives progress indications when the node is synchronising with the chain.
type SyncProgress struct {
	StartingBlock           uint64
	CurrentBlock            uint64
	HighestBlock            uint64
	PulledStates            uint64
	KnownStates             uint64
	SyncedAccounts          uint64
	SyncedAccountBytes      uint64
	SyncedBytecodes         uint64
	SyncedBytecodeBytes     uint64
	SyncedStorage           uint64
	SyncedStorageBytes      uint64
	HealedTrienodes         uint64
	HealedTrienodeBytes     uint64
	HealedBytecodes         uint64
	HealedBytecodeBytes     uint64
	HealingTrienodes        uint64
	HealingBytecode         uint64
	TxIndexFinishedBlocks   uint64
	TxIndexRemainingBlocks  uint64
	StateIndexRemaining     uint64
}

// CallMsg contains parameters for contract calls.
type CallMsg struct {
	From          common.Address
	To            *common.Address
	Gas           uint64
	GasPrice      *big.Int
	GasFeeCap     *big.Int
	GasTipCap     *big.Int
	Value         *big.Int
	Data          []byte
	AccessList    types.AccessList
	BlobGasFeeCap *big.Int
	BlobHashes    []common.Hash
}

// FilterQuery contains options for contract log filtering.
type FilterQuery struct {
	BlockHash *common.Hash
	FromBlock *big.Int
	ToBlock   *big.Int
	Addresses []common.Address
	Topics    [][]common.Hash
}

// FeeHistory provides recent fee market data.
type FeeHistory struct {
	OldestBlock  *big.Int
	Reward       [][]*big.Int
	BaseFee      []*big.Int
	GasUsedRatio []float64
}
