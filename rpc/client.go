package rpc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync/atomic"
)

// Client represents a connection to an RPC server (HTTP/HTTPS).
type Client struct {
	httpClient *http.Client
	endpoint   string
	closeCh    chan struct{}
	closed     uint32
	nextID     atomic.Uint32
}

type jsonrpcRequest struct {
	JSONRPC string        `json:"jsonrpc"`
	ID      interface{}   `json:"id"`
	Method  string        `json:"method"`
	Params  []interface{} `json:"params,omitempty"`
}

type jsonrpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      interface{}     `json:"id"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *jsonrpcError   `json:"error,omitempty"`
}

type jsonrpcError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

func (e *jsonrpcError) Error() string {
	return fmt.Sprintf("jsonrpc error %d: %s", e.Code, e.Message)
}

// DialContext creates a new RPC client for the given URL (http/https).
func DialContext(ctx context.Context, rawurl string) (*Client, error) {
	u, err := url.Parse(rawurl)
	if err != nil {
		return nil, err
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("unsupported scheme %q", u.Scheme)
	}
	c := &Client{
		httpClient: &http.Client{},
		endpoint:   rawurl,
		closeCh:    make(chan struct{}),
	}
	return c, nil
}

// Close closes the client.
func (c *Client) Close() {
	if atomic.CompareAndSwapUint32(&c.closed, 0, 1) {
		close(c.closeCh)
	}
}

// CallContext performs a JSON-RPC call. result must be a pointer to a value that can hold the response.
func (c *Client) CallContext(ctx context.Context, result interface{}, method string, args ...interface{}) error {
	if atomic.LoadUint32(&c.closed) != 0 {
		return io.EOF
	}
	id := c.nextID.Add(1)
	req := jsonrpcRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  args,
	}
	body, err := json.Marshal(req)
	if err != nil {
		return err
	}
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("http status %d", resp.StatusCode)
	}
	var jresp jsonrpcResponse
	if err := json.NewDecoder(resp.Body).Decode(&jresp); err != nil {
		return err
	}
	if jresp.Error != nil {
		return jresp.Error
	}
	if jresp.Result == nil {
		return nil
	}
	return json.Unmarshal(jresp.Result, result)
}

// BatchElem is an element in a batch request.
type BatchElem struct {
	Method string
	Args   []interface{}
	Result interface{}
	Error  error
}

// BatchCallContext sends a batch of requests and waits for all responses.
func (c *Client) BatchCallContext(ctx context.Context, b []BatchElem) error {
	if atomic.LoadUint32(&c.closed) != 0 {
		return io.EOF
	}
	reqs := make([]jsonrpcRequest, len(b))
	ids := make([]uint32, len(b))
	for i := range b {
		ids[i] = c.nextID.Add(1)
		reqs[i] = jsonrpcRequest{
			JSONRPC: "2.0",
			ID:      ids[i],
			Method:  b[i].Method,
			Params:  b[i].Args,
		}
	}
	body, err := json.Marshal(reqs)
	if err != nil {
		return err
	}
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("http status %d", resp.StatusCode)
	}
	var responses []jsonrpcResponse
	if err := json.NewDecoder(resp.Body).Decode(&responses); err != nil {
		return err
	}
	if len(responses) != len(b) {
		return fmt.Errorf("batch response length %d != request length %d", len(responses), len(b))
	}
	idToIndex := make(map[float64]int)
	for i, id := range ids {
		idToIndex[float64(id)] = i
	}
	for _, jresp := range responses {
		idx := -1
		switch id := jresp.ID.(type) {
		case float64:
			idx = idToIndex[id]
		}
		if idx < 0 || idx >= len(b) {
			continue
		}
		if jresp.Error != nil {
			b[idx].Error = jresp.Error
			continue
		}
		if jresp.Result != nil && b[idx].Result != nil {
			b[idx].Error = json.Unmarshal(jresp.Result, b[idx].Result)
		}
	}
	return nil
}
