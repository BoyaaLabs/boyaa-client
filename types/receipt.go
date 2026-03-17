package types

import (
	"encoding/json"
	"math/big"

	"github.com/BoyaaLabs/boyaa-client/common"
	"github.com/BoyaaLabs/boyaa-client/hexutil"
)

// Receipt represents the results of a transaction.
type Receipt struct {
	Type              uint8           `json:"type,omitempty"`
	PostState         []byte          `json:"root"`
	Status            uint64          `json:"status"`
	CumulativeGasUsed uint64          `json:"cumulativeGasUsed"`
	Bloom             Bloom           `json:"logsBloom"`
	Logs              []*Log          `json:"logs"`
	TxHash            common.Hash     `json:"transactionHash"`
	ContractAddress   common.Address  `json:"contractAddress"`
	GasUsed           uint64          `json:"gasUsed"`
	EffectiveGasPrice *big.Int        `json:"effectiveGasPrice,omitempty"`
	BlobGasUsed       uint64          `json:"blobGasUsed,omitempty"`
	BlobGasPrice      *big.Int        `json:"blobGasPrice,omitempty"`
	BlockHash         common.Hash     `json:"blockHash,omitempty"`
	BlockNumber       *big.Int        `json:"blockNumber,omitempty"`
	TransactionIndex  uint            `json:"transactionIndex"`

	// Boyaa chain extensions
	From     common.Address  `json:"from"`
	To       *common.Address `json:"to"`
	FeePayer *common.Address `json:"feePayer,omitempty"`
}

func (r *Receipt) UnmarshalJSON(input []byte) error {
	type dec struct {
		Type              hexutil.Uint64   `json:"type,omitempty"`
		PostState         hexutil.Bytes    `json:"root"`
		Status            hexutil.Uint64   `json:"status"`
		CumulativeGasUsed hexutil.Uint64   `json:"cumulativeGasUsed"`
		Bloom             Bloom            `json:"logsBloom"`
		Logs              []*Log           `json:"logs"`
		TxHash            common.Hash      `json:"transactionHash"`
		ContractAddress   common.Address   `json:"contractAddress"`
		GasUsed           hexutil.Uint64   `json:"gasUsed"`
		EffectiveGasPrice *hexutil.Big     `json:"effectiveGasPrice,omitempty"`
		BlobGasUsed       hexutil.Uint64   `json:"blobGasUsed,omitempty"`
		BlobGasPrice      *hexutil.Big     `json:"blobGasPrice,omitempty"`
		BlockHash         common.Hash      `json:"blockHash,omitempty"`
		BlockNumber       *hexutil.Big     `json:"blockNumber,omitempty"`
		TransactionIndex  hexutil.Uint     `json:"transactionIndex"`
		From              common.Address   `json:"from"`
		To                *common.Address  `json:"to"`
		FeePayer          *common.Address  `json:"feePayer,omitempty"`
	}
	var d dec
	if err := json.Unmarshal(input, &d); err != nil {
		return err
	}
	r.Type = uint8(d.Type)
	r.PostState = d.PostState
	r.Status = uint64(d.Status)
	r.CumulativeGasUsed = uint64(d.CumulativeGasUsed)
	r.Bloom = d.Bloom
	r.Logs = d.Logs
	r.TxHash = d.TxHash
	r.ContractAddress = d.ContractAddress
	r.GasUsed = uint64(d.GasUsed)
	if d.EffectiveGasPrice != nil {
		r.EffectiveGasPrice = (*big.Int)(d.EffectiveGasPrice)
	}
	r.BlobGasUsed = uint64(d.BlobGasUsed)
	if d.BlobGasPrice != nil {
		r.BlobGasPrice = (*big.Int)(d.BlobGasPrice)
	}
	r.BlockHash = d.BlockHash
	if d.BlockNumber != nil {
		r.BlockNumber = (*big.Int)(d.BlockNumber)
	}
	r.TransactionIndex = uint(d.TransactionIndex)
	r.From = d.From
	r.To = d.To
	r.FeePayer = d.FeePayer
	return nil
}
