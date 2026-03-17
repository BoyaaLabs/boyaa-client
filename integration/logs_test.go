package integration

import (
	"testing"

	"github.com/BoyaaLabs/boyaa-client/ethereum"
)

func TestFilterLogs(t *testing.T) {
	ec := dial(t, rpcURL(t))

	fromBlock := testLogFromBlock()
	toBlock := testLogToBlock()
	if fromBlock == nil || toBlock == nil {
		fromBlock = testBlockNumber()
		if fromBlock == nil {
			t.Skip("BOYAA_TEST_LOG_FROM_BLOCK / BOYAA_TEST_BLOCK_NUMBER not set")
		}
		toBlock = fromBlock
	}

	c, cancel := ctx()
	defer cancel()

	logs, err := ec.FilterLogs(c, ethereum.FilterQuery{
		FromBlock: fromBlock,
		ToBlock:   toBlock,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("FilterLogs (blocks %s-%s): %d logs", fromBlock, toBlock, len(logs))
	for i, log := range logs {
		if i >= 5 {
			t.Logf("  ... (%d more logs)", len(logs)-5)
			break
		}
		t.Logf("  Log[%d]: block=%d txIndex=%d logIndex=%d addr=%s topics=%d data=%d bytes",
			i, log.BlockNumber, log.TxIndex, log.Index, log.Address.Hex(), len(log.Topics), len(log.Data))
	}
}
