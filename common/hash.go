package common

import (
	"encoding/hex"
	"fmt"
)

const HashLength = 32

// Hash represents the 32 byte Keccak256 hash of arbitrary data.
type Hash [HashLength]byte

// BytesToHash sets b to hash.
func BytesToHash(b []byte) Hash {
	var h Hash
	h.SetBytes(b)
	return h
}

// HexToHash sets byte representation of s to hash.
func HexToHash(s string) Hash { return BytesToHash(FromHex(s)) }

func (h *Hash) SetBytes(b []byte) {
	if len(b) > len(h) {
		b = b[len(b)-HashLength:]
	}
	copy(h[HashLength-len(b):], b)
}

// Bytes gets the byte representation.
func (h Hash) Bytes() []byte { return h[:] }

// Hex converts a hash to a hex string.
func (h Hash) Hex() string { return "0x" + hex.EncodeToString(h[:]) }

// String implements fmt.Stringer.
func (h Hash) String() string { return h.Hex() }

// UnmarshalJSON parses a hash in hex syntax. JSON null resets to zero hash.
func (h *Hash) UnmarshalJSON(input []byte) error {
	if string(input) == "null" {
		*h = Hash{}
		return nil
	}
	if len(input) < 2 || input[0] != '"' || input[len(input)-1] != '"' {
		return fmt.Errorf("hash must be a hex string")
	}
	b := FromHex(string(input[1 : len(input)-1]))
	if len(b) != HashLength {
		return fmt.Errorf("hash has length %d, want %d", len(b), HashLength)
	}
	h.SetBytes(b)
	return nil
}

// MarshalJSON returns the hex representation of h.
func (h Hash) MarshalJSON() ([]byte, error) {
	return []byte(`"` + h.Hex() + `"`), nil
}
