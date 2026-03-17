package hexutil

import (
	"encoding/hex"
	"fmt"
	"math/big"
	"strconv"
)

// Big marshals as hex string with 0x prefix.
type Big big.Int

// UnmarshalJSON decodes a hex string into Big. JSON null is decoded as zero.
func (b *Big) UnmarshalJSON(input []byte) error {
	if string(input) == "null" {
		(*big.Int)(b).SetUint64(0)
		return nil
	}
	if len(input) < 2 || input[0] != '"' || input[len(input)-1] != '"' {
		return fmt.Errorf("hex number must be a string")
	}
	s := string(input[1 : len(input)-1])
	_, ok := (*big.Int)(b).SetString(s, 0)
	if !ok {
		return fmt.Errorf("invalid hex number %q", s)
	}
	return nil
}

// MarshalJSON encodes as hex string with 0x prefix.
func (b Big) MarshalJSON() ([]byte, error) {
	return []byte(`"` + EncodeBig((*big.Int)(&b)) + `"`), nil
}

// Bytes marshals as hex string with 0x prefix.
type Bytes []byte

// UnmarshalJSON decodes a hex string into Bytes. JSON null is decoded as nil.
func (b *Bytes) UnmarshalJSON(input []byte) error {
	if string(input) == "null" {
		*b = nil
		return nil
	}
	if len(input) < 2 || input[0] != '"' || input[len(input)-1] != '"' {
		return fmt.Errorf("hex bytes must be a string")
	}
	dec, err := hex.DecodeString(stringsTrimPrefix(string(input[1:len(input)-1]), "0x"))
	if err != nil {
		return err
	}
	*b = dec
	return nil
}

// MarshalJSON encodes as hex string with 0x prefix.
func (b Bytes) MarshalJSON() ([]byte, error) {
	return []byte(`"` + Encode(b) + `"`), nil
}

func stringsTrimPrefix(s, prefix string) string {
	if len(s) >= len(prefix) && s[:len(prefix)] == prefix {
		return s[len(prefix):]
	}
	return s
}

// Uint64 marshals as hex string.
type Uint64 uint64

// UnmarshalJSON decodes a hex string into Uint64. JSON null is decoded as zero.
func (u *Uint64) UnmarshalJSON(input []byte) error {
	if string(input) == "null" {
		*u = 0
		return nil
	}
	if len(input) < 2 || input[0] != '"' || input[len(input)-1] != '"' {
		return fmt.Errorf("hex number must be a string")
	}
	s := stringsTrimPrefix(string(input[1:len(input)-1]), "0x")
	v, err := strconv.ParseUint(s, 16, 64)
	if err != nil {
		return err
	}
	*u = Uint64(v)
	return nil
}

// MarshalJSON encodes as hex string.
func (u Uint64) MarshalJSON() ([]byte, error) {
	return []byte(`"` + EncodeUint64(uint64(u)) + `"`), nil
}

// Uint marshals as hex string.
type Uint uint

// UnmarshalJSON decodes a hex string into Uint. JSON null is decoded as zero.
func (u *Uint) UnmarshalJSON(input []byte) error {
	if string(input) == "null" {
		*u = 0
		return nil
	}
	if len(input) < 2 || input[0] != '"' || input[len(input)-1] != '"' {
		return fmt.Errorf("hex number must be a string")
	}
	s := stringsTrimPrefix(string(input[1:len(input)-1]), "0x")
	v, err := strconv.ParseUint(s, 16, 64)
	if err != nil {
		return err
	}
	*u = Uint(v)
	return nil
}

// MarshalJSON encodes as hex string.
func (u Uint) MarshalJSON() ([]byte, error) {
	return []byte(`"` + EncodeUint64(uint64(u)) + `"`), nil
}

// Encode encodes b as hex string with 0x prefix.
func Encode(b []byte) string {
	return "0x" + hex.EncodeToString(b)
}

// EncodeBig encodes bigint as hex string with 0x prefix.
func EncodeBig(bigint *big.Int) string {
	if bigint == nil || bigint.Sign() == 0 {
		return "0x0"
	}
	if bigint.Sign() > 0 {
		return "0x" + bigint.Text(16)
	}
	return "-0x" + bigint.Text(16)[1:]
}

// EncodeUint64 encodes i as hex string with 0x prefix.
func EncodeUint64(i uint64) string {
	return "0x" + strconv.FormatUint(i, 16)
}

// UnmarshalFixedJSON decodes fixed-size hex from JSON string into dst.
func UnmarshalFixedJSON(typ string, input []byte, dst []byte) error {
	if len(input) < 2 || input[0] != '"' || input[len(input)-1] != '"' {
		return fmt.Errorf("%s must be a hex string", typ)
	}
	b := commonFromHex(string(input[1 : len(input)-1]))
	if len(b) != len(dst) {
		return fmt.Errorf("%s has length %d, want %d", typ, len(b), len(dst))
	}
	copy(dst, b)
	return nil
}

func commonFromHex(s string) []byte {
	s = stringsTrimPrefix(s, "0x")
	if len(s)%2 == 1 {
		s = "0" + s
	}
	b, _ := hex.DecodeString(s)
	return b
}
