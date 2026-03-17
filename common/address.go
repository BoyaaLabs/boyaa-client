package common

import (
	"encoding/hex"
	"fmt"
)

const AddressLength = 20

// Address represents the 20 byte address of an Ethereum account.
type Address [AddressLength]byte

// BytesToAddress returns Address with value b.
func BytesToAddress(b []byte) Address {
	var a Address
	a.SetBytes(b)
	return a
}

// HexToAddress returns Address with byte values of s (hex string with optional 0x prefix).
func HexToAddress(s string) Address {
	return BytesToAddress(FromHex(s))
}

func (a *Address) SetBytes(b []byte) {
	if len(b) > len(a) {
		b = b[len(b)-AddressLength:]
	}
	copy(a[AddressLength-len(b):], b)
}

// Bytes returns the raw address bytes.
func (a Address) Bytes() []byte { return a[:] }

// Hex returns a hex string representation (with 0x prefix).
func (a Address) Hex() string {
	return "0x" + hex.EncodeToString(a[:])
}

// String implements fmt.Stringer.
func (a Address) String() string { return a.Hex() }

// UnmarshalJSON parses a hash in hex syntax. JSON null resets to zero address.
func (a *Address) UnmarshalJSON(input []byte) error {
	if string(input) == "null" {
		*a = Address{}
		return nil
	}
	if len(input) < 2 || input[0] != '"' || input[len(input)-1] != '"' {
		return fmt.Errorf("address must be a hex string")
	}
	b := FromHex(string(input[1 : len(input)-1]))
	if len(b) != AddressLength {
		return fmt.Errorf("address has length %d, want %d", len(b), AddressLength)
	}
	a.SetBytes(b)
	return nil
}

// MarshalJSON returns the hex representation of a.
func (a Address) MarshalJSON() ([]byte, error) {
	return []byte(`"` + a.Hex() + `"`), nil
}
