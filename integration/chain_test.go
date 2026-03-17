package integration

import (
	"testing"
)

func TestChainID(t *testing.T) {
	ec := dial(t, rpcURL(t))
	c, cancel := ctx()
	defer cancel()

	chainID, err := ec.ChainID(c)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("ChainID: %s", chainID)
	if chainID.Sign() <= 0 {
		t.Fatal("chain ID should be positive")
	}
}

func TestBlockNumber(t *testing.T) {
	ec := dial(t, rpcURL(t))
	c, cancel := ctx()
	defer cancel()

	n, err := ec.BlockNumber(c)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("BlockNumber: %d", n)
	if n == 0 {
		t.Fatal("block number should not be 0")
	}
}

func TestNetworkID(t *testing.T) {
	ec := dial(t, rpcURL(t))
	c, cancel := ctx()
	defer cancel()

	id, err := ec.NetworkID(c)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("NetworkID: %s", id)
}

func TestPeerCount(t *testing.T) {
	ec := dial(t, rpcURL(t))
	c, cancel := ctx()
	defer cancel()

	count, err := ec.PeerCount(c)
	if err != nil {
		t.Logf("PeerCount not supported or error: %v", err)
		t.Skip("net_peerCount not available")
	}
	t.Logf("PeerCount: %d", count)
}

func TestSyncProgress(t *testing.T) {
	ec := dial(t, rpcURL(t))
	c, cancel := ctx()
	defer cancel()

	progress, err := ec.SyncProgress(c)
	if err != nil {
		t.Fatal(err)
	}
	if progress == nil {
		t.Log("SyncProgress: not syncing (node is synced)")
	} else {
		t.Logf("SyncProgress: current=%d highest=%d", progress.CurrentBlock, progress.HighestBlock)
	}
}
