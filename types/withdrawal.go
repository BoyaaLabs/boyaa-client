package types

import (
	"encoding/json"

	"github.com/BoyaaLabs/boyaa-client/common"
	"github.com/BoyaaLabs/boyaa-client/hexutil"
)

// Withdrawal represents a validator withdrawal (EIP-4895).
type Withdrawal struct {
	Index     uint64         `json:"index"`
	Validator uint64         `json:"validatorIndex"`
	Address   common.Address `json:"address"`
	Amount    uint64         `json:"amount"`
}

func (w Withdrawal) MarshalJSON() ([]byte, error) {
	type enc struct {
		Index     hexutil.Uint64 `json:"index"`
		Validator hexutil.Uint64 `json:"validatorIndex"`
		Address   common.Address `json:"address"`
		Amount    hexutil.Uint64 `json:"amount"`
	}
	return json.Marshal(&enc{
		Index:     hexutil.Uint64(w.Index),
		Validator: hexutil.Uint64(w.Validator),
		Address:   w.Address,
		Amount:    hexutil.Uint64(w.Amount),
	})
}

func (w *Withdrawal) UnmarshalJSON(input []byte) error {
	type dec struct {
		Index     *hexutil.Uint64 `json:"index"`
		Validator *hexutil.Uint64 `json:"validatorIndex"`
		Address   *common.Address `json:"address"`
		Amount    *hexutil.Uint64 `json:"amount"`
	}
	var d dec
	if err := json.Unmarshal(input, &d); err != nil {
		return err
	}
	if d.Index != nil {
		w.Index = uint64(*d.Index)
	}
	if d.Validator != nil {
		w.Validator = uint64(*d.Validator)
	}
	if d.Address != nil {
		w.Address = *d.Address
	}
	if d.Amount != nil {
		w.Amount = uint64(*d.Amount)
	}
	return nil
}
