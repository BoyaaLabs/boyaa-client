package types

import (
	"math/big"

	"github.com/BoyaaLabs/boyaa-client/common"
)

// Block represents an Ethereum block (read-only from RPC).
type Block struct {
	header       *Header
	transactions []*Transaction
	uncles       []*Header
	withdrawals  []*Withdrawal
	hash         common.Hash
}

// NewBlockWithHeader creates a block with the given header.
func NewBlockWithHeader(header *Header) *Block {
	b := &Block{header: header}
	if header != nil && header.HashValue != (common.Hash{}) {
		b.hash = header.HashValue
	}
	return b
}

// WithBody returns a new block with the provided body.
func (b *Block) WithBody(body Body) *Block {
	block := &Block{
		header:       b.header,
		transactions: body.Transactions,
		uncles:       body.Uncles,
		withdrawals:  body.Withdrawals,
		hash:         b.hash,
	}
	return block
}

// Header returns the block header.
func (b *Block) Header() *Header { return b.header }

// Hash returns the block hash.
func (b *Block) Hash() common.Hash {
	if b.hash != (common.Hash{}) {
		return b.hash
	}
	if b.header != nil {
		return b.header.Hash()
	}
	return common.Hash{}
}

func (b *Block) Transactions() Transactions  { return b.transactions }
func (b *Block) Uncles() []*Header           { return b.uncles }
func (b *Block) Withdrawals() []*Withdrawal  { return b.withdrawals }

func (b *Block) Number() *big.Int {
	if b.header == nil || b.header.Number == nil {
		return new(big.Int)
	}
	return new(big.Int).Set(b.header.Number)
}

func (b *Block) NumberU64() uint64 {
	if b.header == nil || b.header.Number == nil {
		return 0
	}
	return b.header.Number.Uint64()
}

func (b *Block) GasLimit() uint64 {
	if b.header == nil {
		return 0
	}
	return b.header.GasLimit
}

func (b *Block) GasUsed() uint64 {
	if b.header == nil {
		return 0
	}
	return b.header.GasUsed
}

func (b *Block) Time() uint64 {
	if b.header == nil {
		return 0
	}
	return b.header.Time
}

func (b *Block) Difficulty() *big.Int {
	if b.header == nil || b.header.Difficulty == nil {
		return new(big.Int)
	}
	return new(big.Int).Set(b.header.Difficulty)
}

func (b *Block) BaseFee() *big.Int {
	if b.header == nil || b.header.BaseFee == nil {
		return nil
	}
	return new(big.Int).Set(b.header.BaseFee)
}

func (b *Block) Coinbase() common.Address {
	if b.header == nil {
		return common.Address{}
	}
	return b.header.Coinbase
}

func (b *Block) Root() common.Hash {
	if b.header == nil {
		return common.Hash{}
	}
	return b.header.Root
}

func (b *Block) ParentHash() common.Hash {
	if b.header == nil {
		return common.Hash{}
	}
	return b.header.ParentHash
}

func (b *Block) TxHash() common.Hash {
	if b.header == nil {
		return common.Hash{}
	}
	return b.header.TxHash
}

func (b *Block) ReceiptHash() common.Hash {
	if b.header == nil {
		return common.Hash{}
	}
	return b.header.ReceiptHash
}

func (b *Block) UncleHash() common.Hash {
	if b.header == nil {
		return common.Hash{}
	}
	return b.header.UncleHash
}

func (b *Block) Extra() []byte {
	if b.header == nil {
		return nil
	}
	cpy := make([]byte, len(b.header.Extra))
	copy(cpy, b.header.Extra)
	return cpy
}

func (b *Block) Bloom() Bloom {
	if b.header == nil {
		return Bloom{}
	}
	return b.header.Bloom
}

func (b *Block) MixDigest() common.Hash {
	if b.header == nil {
		return common.Hash{}
	}
	return b.header.MixDigest
}

func (b *Block) BeaconRoot() *common.Hash {
	if b.header == nil {
		return nil
	}
	return b.header.ParentBeaconRoot
}

func (b *Block) RequestsHash() *common.Hash {
	if b.header == nil {
		return nil
	}
	return b.header.RequestsHash
}

func (b *Block) ExcessBlobGas() *uint64 {
	if b.header == nil || b.header.ExcessBlobGas == nil {
		return nil
	}
	v := *b.header.ExcessBlobGas
	return &v
}

func (b *Block) BlobGasUsed() *uint64 {
	if b.header == nil || b.header.BlobGasUsed == nil {
		return nil
	}
	v := *b.header.BlobGasUsed
	return &v
}

func (b *Block) SlotNumber() *uint64 {
	if b.header == nil || b.header.SlotNumber == nil {
		return nil
	}
	v := *b.header.SlotNumber
	return &v
}

func (b *Block) Transaction(hash common.Hash) *Transaction {
	for _, tx := range b.transactions {
		if tx.Hash() == hash {
			return tx
		}
	}
	return nil
}

func (b *Block) Body() *Body {
	return &Body{b.transactions, b.uncles, b.withdrawals}
}

type Blocks []*Block
