package common

import (
	"encoding/hex"
	"strings"
)

// FromHex decodes a hex string with optional 0x prefix.
func FromHex(s string) []byte {
	s = strings.TrimPrefix(s, "0x")
	if len(s)%2 == 1 {
		s = "0" + s
	}
	b, _ := hex.DecodeString(s)
	return b
}
