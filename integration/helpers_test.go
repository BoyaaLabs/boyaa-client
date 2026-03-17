package integration

import (
	"context"
	"testing"
	"time"

	"github.com/BoyaaLabs/boyaa-client/ethclient"
)

func dial(t *testing.T, url string) *ethclient.Client {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ec, err := ethclient.DialContext(ctx, url)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	t.Cleanup(ec.Close)
	return ec
}

func ctx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 30*time.Second)
}
