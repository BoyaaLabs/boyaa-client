package types

import (
	"encoding/json"

	"github.com/BoyaaLabs/boyaa-client/common"
	"github.com/BoyaaLabs/boyaa-client/hexutil"
)

// Log represents a contract log event.
type Log struct {
	Address     common.Address `json:"address"`
	Topics      []common.Hash  `json:"topics"`
	Data        []byte         `json:"data"`
	BlockNumber uint64         `json:"blockNumber"`
	TxHash      common.Hash    `json:"transactionHash"`
	TxIndex     uint           `json:"transactionIndex"`
	BlockHash   common.Hash    `json:"blockHash"`
	Index       uint           `json:"logIndex"`
	Removed     bool           `json:"removed"`
}

func (l *Log) UnmarshalJSON(input []byte) error {
	type dec struct {
		Address     common.Address `json:"address"`
		Topics      []common.Hash  `json:"topics"`
		Data        hexutil.Bytes   `json:"data"`
		BlockNumber hexutil.Uint64 `json:"blockNumber"`
		TxHash      common.Hash    `json:"transactionHash"`
		TxIndex     hexutil.Uint    `json:"transactionIndex"`
		BlockHash   common.Hash    `json:"blockHash"`
		Index       hexutil.Uint    `json:"logIndex"`
		Removed     bool            `json:"removed"`
	}
	var d dec
	if err := json.Unmarshal(input, &d); err != nil {
		return err
	}
	l.Address = d.Address
	l.Topics = d.Topics
	l.Data = d.Data
	l.BlockNumber = uint64(d.BlockNumber)
	l.TxHash = d.TxHash
	l.TxIndex = uint(d.TxIndex)
	l.BlockHash = d.BlockHash
	l.Index = uint(d.Index)
	l.Removed = d.Removed
	return nil
}
