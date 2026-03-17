package types

import (
	"encoding/json"
	"math/big"

	"github.com/BoyaaLabs/boyaa-client/common"
	"github.com/BoyaaLabs/boyaa-client/hexutil"
)

// Header represents a block header (JSON-compatible with Ethereum RPC).
type Header struct {
	ParentHash       common.Hash    `json:"parentHash"`
	UncleHash        common.Hash    `json:"sha3Uncles"`
	Coinbase         common.Address `json:"miner"`
	Root             common.Hash    `json:"stateRoot"`
	TxHash           common.Hash    `json:"transactionsRoot"`
	ReceiptHash      common.Hash    `json:"receiptsRoot"`
	Bloom            Bloom          `json:"logsBloom"`
	Difficulty       *big.Int       `json:"difficulty"`
	Number           *big.Int       `json:"number"`
	GasLimit         uint64         `json:"gasLimit"`
	GasUsed          uint64         `json:"gasUsed"`
	Time             uint64         `json:"timestamp"`
	Extra            []byte         `json:"extraData"`
	MixDigest        common.Hash    `json:"mixHash"`
	Nonce            BlockNonce     `json:"nonce"`
	BaseFee          *big.Int       `json:"baseFeePerGas,omitempty"`
	WithdrawalsHash  *common.Hash   `json:"withdrawalsRoot,omitempty"`
	BlobGasUsed      *uint64        `json:"blobGasUsed,omitempty"`
	ExcessBlobGas    *uint64        `json:"excessBlobGas,omitempty"`
	ParentBeaconRoot *common.Hash   `json:"parentBeaconBlockRoot,omitempty"`
	RequestsHash     *common.Hash   `json:"requestsHash,omitempty"`
	SlotNumber       *uint64        `json:"slotNumber,omitempty"`

	// HashValue is set from RPC response when available (block hash).
	HashValue common.Hash `json:"hash"`
}

type BlockNonce [8]byte

func (n *BlockNonce) UnmarshalJSON(input []byte) error {
	return hexutil.UnmarshalFixedJSON("BlockNonce", input, n[:])
}

func (h *Header) Hash() common.Hash {
	if h.HashValue != (common.Hash{}) {
		return h.HashValue
	}
	return common.Hash{}
}

func (h *Header) UnmarshalJSON(input []byte) error {
	type decHeader struct {
		ParentHash       *common.Hash    `json:"parentHash"`
		UncleHash        *common.Hash    `json:"sha3Uncles"`
		Coinbase         *common.Address `json:"miner"`
		Root             *common.Hash    `json:"stateRoot"`
		TxHash           *common.Hash    `json:"transactionsRoot"`
		ReceiptHash      *common.Hash    `json:"receiptsRoot"`
		Bloom            *Bloom          `json:"logsBloom"`
		Difficulty       *hexutil.Big    `json:"difficulty"`
		Number           *hexutil.Big    `json:"number"`
		GasLimit         *hexutil.Uint64 `json:"gasLimit"`
		GasUsed          *hexutil.Uint64 `json:"gasUsed"`
		Time             *hexutil.Uint64 `json:"timestamp"`
		Extra            *hexutil.Bytes  `json:"extraData"`
		MixDigest        *common.Hash    `json:"mixHash"`
		Nonce            *BlockNonce     `json:"nonce"`
		BaseFee          *hexutil.Big    `json:"baseFeePerGas,omitempty"`
		WithdrawalsHash  *common.Hash    `json:"withdrawalsRoot,omitempty"`
		BlobGasUsed      *hexutil.Uint64 `json:"blobGasUsed,omitempty"`
		ExcessBlobGas    *hexutil.Uint64 `json:"excessBlobGas,omitempty"`
		ParentBeaconRoot *common.Hash    `json:"parentBeaconBlockRoot,omitempty"`
		RequestsHash     *common.Hash    `json:"requestsHash,omitempty"`
		SlotNumber       *hexutil.Uint64 `json:"slotNumber,omitempty"`
		Hash             *common.Hash    `json:"hash"`
	}
	var dec decHeader
	if err := json.Unmarshal(input, &dec); err != nil {
		return err
	}
	if dec.ParentHash != nil {
		h.ParentHash = *dec.ParentHash
	}
	if dec.UncleHash != nil {
		h.UncleHash = *dec.UncleHash
	}
	if dec.Coinbase != nil {
		h.Coinbase = *dec.Coinbase
	}
	if dec.Root != nil {
		h.Root = *dec.Root
	}
	if dec.TxHash != nil {
		h.TxHash = *dec.TxHash
	}
	if dec.ReceiptHash != nil {
		h.ReceiptHash = *dec.ReceiptHash
	}
	if dec.Bloom != nil {
		h.Bloom = *dec.Bloom
	}
	if dec.Difficulty != nil {
		h.Difficulty = (*big.Int)(dec.Difficulty)
	}
	if dec.Number != nil {
		h.Number = (*big.Int)(dec.Number)
	}
	if dec.GasLimit != nil {
		h.GasLimit = uint64(*dec.GasLimit)
	}
	if dec.GasUsed != nil {
		h.GasUsed = uint64(*dec.GasUsed)
	}
	if dec.Time != nil {
		h.Time = uint64(*dec.Time)
	}
	if dec.Extra != nil {
		h.Extra = []byte(*dec.Extra)
	}
	if dec.MixDigest != nil {
		h.MixDigest = *dec.MixDigest
	}
	if dec.Nonce != nil {
		h.Nonce = *dec.Nonce
	}
	if dec.BaseFee != nil {
		h.BaseFee = (*big.Int)(dec.BaseFee)
	}
	if dec.WithdrawalsHash != nil {
		h.WithdrawalsHash = dec.WithdrawalsHash
	}
	if dec.BlobGasUsed != nil {
		h.BlobGasUsed = (*uint64)(dec.BlobGasUsed)
	}
	if dec.ExcessBlobGas != nil {
		h.ExcessBlobGas = (*uint64)(dec.ExcessBlobGas)
	}
	if dec.ParentBeaconRoot != nil {
		h.ParentBeaconRoot = dec.ParentBeaconRoot
	}
	if dec.RequestsHash != nil {
		h.RequestsHash = dec.RequestsHash
	}
	if dec.SlotNumber != nil {
		h.SlotNumber = (*uint64)(dec.SlotNumber)
	}
	if dec.Hash != nil {
		h.HashValue = *dec.Hash
	}
	return nil
}
