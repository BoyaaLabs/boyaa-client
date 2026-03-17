package types

import "github.com/BoyaaLabs/boyaa-client/hexutil"

const BloomByteLength = 256

// Bloom represents a 2048-bit bloom filter.
type Bloom [BloomByteLength]byte

func (b *Bloom) UnmarshalJSON(input []byte) error {
	return hexutil.UnmarshalFixedJSON("Bloom", input, b[:])
}

func (b Bloom) MarshalJSON() ([]byte, error) {
	return []byte(`"` + hexutil.Encode(b[:]) + `"`), nil
}
