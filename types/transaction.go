package types

import (
	"encoding/json"
	"math/big"
	"sync"

	"github.com/BoyaaLabs/boyaa-client/common"
	"github.com/BoyaaLabs/boyaa-client/hexutil"
)

const (
	LegacyTxType     = 0x00
	AccessListTxType = 0x01
	DynamicFeeTxType = 0x02
	BlobTxType       = 0x03
	SetCodeTxType    = 0x04
	BoyaaTxType      = 0x76
)

// Call represents a single call within a Boyaa batched transaction.
type Call struct {
	To    *common.Address `json:"to"`
	Value *hexutil.Big    `json:"value"`
	Input *hexutil.Bytes  `json:"input"`
}

// Signature represents a nested signature object used by Boyaa chain transactions.
type Signature struct {
	Type    string          `json:"type,omitempty"`
	R       *hexutil.Big    `json:"r"`
	S       *hexutil.Big    `json:"s"`
	YParity *hexutil.Uint64 `json:"yParity,omitempty"`
	V       *hexutil.Uint64 `json:"v,omitempty"`
}

// Transaction is a read-only view of an Ethereum transaction (from RPC).
type Transaction struct {
	inner   txJSON
	hash    common.Hash
	from    common.Address
	hashSet bool
	fromSet bool
	mu      sync.Mutex
}

type txJSON struct {
	// Standard EVM fields
	Type                 *hexutil.Uint64 `json:"type"`
	Hash                 *common.Hash    `json:"hash"`
	From                 *common.Address `json:"from"`
	ChainID              *hexutil.Big    `json:"chainId,omitempty"`
	Nonce                *hexutil.Uint64 `json:"nonce"`
	To                   *common.Address `json:"to"`
	Gas                  *hexutil.Uint64 `json:"gas"`
	GasPrice             *hexutil.Big    `json:"gasPrice"`
	MaxPriorityFeePerGas *hexutil.Big    `json:"maxPriorityFeePerGas"`
	MaxFeePerGas         *hexutil.Big    `json:"maxFeePerGas"`
	MaxFeePerBlobGas     *hexutil.Big    `json:"maxFeePerBlobGas,omitempty"`
	Value                *hexutil.Big    `json:"value"`
	Input                *hexutil.Bytes  `json:"input"`
	AccessList           *AccessList     `json:"accessList,omitempty"`
	BlobVersionedHashes  []common.Hash   `json:"blobVersionedHashes,omitempty"`

	// Standard EVM top-level signature (legacy/EIP-1559/EIP-4844 etc.)
	V       *hexutil.Big    `json:"v"`
	R       *hexutil.Big    `json:"r"`
	S       *hexutil.Big    `json:"s"`
	YParity *hexutil.Uint64 `json:"yParity,omitempty"`

	// Standard EVM block context
	BlockHash        *common.Hash    `json:"blockHash,omitempty"`
	BlockNumber      *hexutil.Big    `json:"blockNumber,omitempty"`
	TransactionIndex *hexutil.Uint64 `json:"transactionIndex,omitempty"`

	// Boyaa chain extensions
	Calls               []Call           `json:"calls,omitempty"`
	NonceKey            *hexutil.Big     `json:"nonceKey,omitempty"`
	TxSignature         *Signature       `json:"signature,omitempty"`
	FeePayerSig         *Signature       `json:"feePayerSignature,omitempty"`
	ValidBefore         *hexutil.Big     `json:"validBefore,omitempty"`
	ValidAfter          *hexutil.Big     `json:"validAfter,omitempty"`
	KeyAuthorization    json.RawMessage  `json:"keyAuthorization,omitempty"`
	AAAuthorizationList json.RawMessage  `json:"aaAuthorizationList,omitempty"`
}

func (t *Transaction) UnmarshalJSON(input []byte) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if err := json.Unmarshal(input, &t.inner); err != nil {
		return err
	}
	if t.inner.Hash != nil {
		t.hash = *t.inner.Hash
		t.hashSet = true
	}
	if t.inner.From != nil {
		t.from = *t.inner.From
		t.fromSet = true
	}
	return nil
}

func (t *Transaction) MarshalJSON() ([]byte, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return json.Marshal(&t.inner)
}

// Hash returns the transaction hash.
func (t *Transaction) Hash() common.Hash {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.hash
}

// Type returns the transaction type.
func (t *Transaction) Type() uint8 {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.inner.Type != nil {
		return uint8(*t.inner.Type)
	}
	return LegacyTxType
}

// ChainId returns the chain ID of the transaction.
func (t *Transaction) ChainId() *big.Int {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.inner.ChainID != nil {
		return (*big.Int)(t.inner.ChainID)
	}
	return new(big.Int)
}

// Nonce returns the sender account nonce of the transaction.
func (t *Transaction) Nonce() uint64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.inner.Nonce != nil {
		return uint64(*t.inner.Nonce)
	}
	return 0
}

// To returns the recipient address.
// For Boyaa 0x76 transactions with a single call, returns the call's target.
func (t *Transaction) To() *common.Address {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.inner.To != nil {
		return t.inner.To
	}
	if len(t.inner.Calls) == 1 {
		return t.inner.Calls[0].To
	}
	return nil
}

// Gas returns the gas limit.
func (t *Transaction) Gas() uint64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.inner.Gas != nil {
		return uint64(*t.inner.Gas)
	}
	return 0
}

// GasPrice returns the gas price (for legacy/access-list txs).
func (t *Transaction) GasPrice() *big.Int {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.inner.GasPrice != nil {
		return new(big.Int).Set((*big.Int)(t.inner.GasPrice))
	}
	return new(big.Int)
}

// GasFeeCap returns the max fee per gas (EIP-1559).
func (t *Transaction) GasFeeCap() *big.Int {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.inner.MaxFeePerGas != nil {
		return new(big.Int).Set((*big.Int)(t.inner.MaxFeePerGas))
	}
	if t.inner.GasPrice != nil {
		return new(big.Int).Set((*big.Int)(t.inner.GasPrice))
	}
	return new(big.Int)
}

// GasTipCap returns the max priority fee per gas (EIP-1559).
func (t *Transaction) GasTipCap() *big.Int {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.inner.MaxPriorityFeePerGas != nil {
		return new(big.Int).Set((*big.Int)(t.inner.MaxPriorityFeePerGas))
	}
	if t.inner.GasPrice != nil {
		return new(big.Int).Set((*big.Int)(t.inner.GasPrice))
	}
	return new(big.Int)
}

// Value returns the ether amount of the transaction.
// For Boyaa 0x76 transactions with a single call, returns the call's value.
func (t *Transaction) Value() *big.Int {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.inner.Value != nil {
		return new(big.Int).Set((*big.Int)(t.inner.Value))
	}
	if len(t.inner.Calls) == 1 && t.inner.Calls[0].Value != nil {
		return new(big.Int).Set((*big.Int)(t.inner.Calls[0].Value))
	}
	return new(big.Int)
}

// Data returns the input data of the transaction.
// For Boyaa 0x76 transactions with a single call, returns the call's input.
func (t *Transaction) Data() []byte {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.inner.Input != nil {
		return []byte(*t.inner.Input)
	}
	if len(t.inner.Calls) == 1 && t.inner.Calls[0].Input != nil {
		return []byte(*t.inner.Calls[0].Input)
	}
	return nil
}

// AccessList returns the access list of the transaction.
func (t *Transaction) AccessList() AccessList {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.inner.AccessList != nil {
		return *t.inner.AccessList
	}
	return nil
}

// BlobGasFeeCap returns the blob gas fee cap (EIP-4844).
func (t *Transaction) BlobGasFeeCap() *big.Int {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.inner.MaxFeePerBlobGas != nil {
		return new(big.Int).Set((*big.Int)(t.inner.MaxFeePerBlobGas))
	}
	return nil
}

// BlobHashes returns the versioned hashes for blob txs.
func (t *Transaction) BlobHashes() []common.Hash {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.inner.BlobVersionedHashes
}

// RawSignatureValues returns v, r, s.
// For Boyaa transactions, extracts from the nested "signature" object;
// falls back to top-level v/r/s for standard EVM transactions.
func (t *Transaction) RawSignatureValues() (v, r, s *big.Int) {
	t.mu.Lock()
	defer t.mu.Unlock()

	// Priority 1: nested signature object (Boyaa chain)
	if sig := t.inner.TxSignature; sig != nil {
		if sig.R != nil {
			r = (*big.Int)(sig.R)
		}
		if sig.S != nil {
			s = (*big.Int)(sig.S)
		}
		if sig.V != nil {
			v = new(big.Int).SetUint64(uint64(*sig.V))
		} else if sig.YParity != nil {
			v = new(big.Int).SetUint64(uint64(*sig.YParity))
		}
		return v, r, s
	}

	// Priority 2: top-level fields (standard EVM)
	if t.inner.V != nil {
		v = (*big.Int)(t.inner.V)
	}
	if t.inner.R != nil {
		r = (*big.Int)(t.inner.R)
	}
	if t.inner.S != nil {
		s = (*big.Int)(t.inner.S)
	}
	return v, r, s
}

// --- Boyaa chain extension accessors ---

// Calls returns the list of calls in a Boyaa batched transaction.
func (t *Transaction) Calls() []Call {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.inner.Calls
}

// NonceKey returns the nonce channel key for Boyaa multi-dimensional nonce.
func (t *Transaction) NonceKey() *big.Int {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.inner.NonceKey != nil {
		return (*big.Int)(t.inner.NonceKey)
	}
	return nil
}

// FeePayerSignature returns the fee payer signature (nil means self-pay).
func (t *Transaction) FeePayerSignature() *Signature {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.inner.FeePayerSig
}

// HasFeePayer returns true if this transaction has a third-party fee payer.
func (t *Transaction) HasFeePayer() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.inner.FeePayerSig != nil
}

// ValidBefore returns the validity upper bound (nil if not set).
func (t *Transaction) ValidBefore() *big.Int {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.inner.ValidBefore != nil {
		return (*big.Int)(t.inner.ValidBefore)
	}
	return nil
}

// ValidAfter returns the validity lower bound (nil if not set).
func (t *Transaction) ValidAfter() *big.Int {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.inner.ValidAfter != nil {
		return (*big.Int)(t.inner.ValidAfter)
	}
	return nil
}

// SignatureType returns the signature algorithm type (e.g. "secp256k1").
func (t *Transaction) SignatureType() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.inner.TxSignature != nil {
		return t.inner.TxSignature.Type
	}
	return ""
}

// SetCachedSender stores the sender for this transaction (used by ethclient).
func (t *Transaction) SetCachedSender(block common.Hash, addr common.Address) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.from = addr
	t.fromSet = true
}

// CachedSender returns the cached sender if set.
func (t *Transaction) CachedSender(block common.Hash) (common.Address, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.fromSet {
		return t.from, true
	}
	return common.Address{}, false
}

type Transactions []*Transaction
