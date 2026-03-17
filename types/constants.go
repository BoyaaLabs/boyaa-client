package types

import "github.com/BoyaaLabs/boyaa-client/common"

var (
	// EmptyUncleHash is the known hash of the empty uncle set (RLP hash of []*Header(nil)).
	EmptyUncleHash = common.HexToHash("1dcc4de8dec75d7aab85b567b6ccd41ad312451b948a7413f0a142fd40d49347")

	// EmptyTxsHash is the known hash of the empty transaction set (empty trie root).
	EmptyTxsHash = common.HexToHash("56e81f171bcc55a6ff8345e692c0f86e5b48e01b996cadc001622fb5e363b421")
)
