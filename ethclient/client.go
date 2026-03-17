// Package ethclient provides a read-only client for the Ethereum RPC API.
package ethclient

import (
	"context"

	"github.com/BoyaaLabs/boyaa-client/rpc"
)

// Client defines typed wrappers for the Ethereum RPC API (read-only, no send transaction).
type Client struct {
	c *rpc.Client
}

// NewClient creates a client that uses the given RPC client.
func NewClient(c *rpc.Client) *Client {
	return &Client{c}
}

// Dial connects a client to the given URL.
func Dial(rawurl string) (*Client, error) {
	return DialContext(context.Background(), rawurl)
}

// DialContext connects a client to the given URL with context.
func DialContext(ctx context.Context, rawurl string) (*Client, error) {
	c, err := rpc.DialContext(ctx, rawurl)
	if err != nil {
		return nil, err
	}
	return NewClient(c), nil
}

// Close closes the underlying RPC connection.
func (ec *Client) Close() {
	ec.c.Close()
}

// Client returns the underlying RPC client.
func (ec *Client) Client() *rpc.Client {
	return ec.c
}
