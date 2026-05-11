package execution

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// Status holds the health snapshot of a Geth (execution layer) node.
type Status struct {
	BlockNumber uint64
	Syncing     bool
	SyncLag     uint64 // blocks behind highest known block (0 when synced)
	PeerCount   int
	ChainID     uint64
}

type Client struct {
	url        string
	httpClient *http.Client
}

func NewClient(url string, timeout time.Duration) *Client {
	return &Client{
		url: url,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) GetStatus(ctx context.Context) (*Status, error) {
	block, err := c.blockNumber(ctx)
	if err != nil {
		return nil, fmt.Errorf("eth_blockNumber: %w", err)
	}

	syncLag, syncing, err := c.syncLag(ctx)
	if err != nil {
		return nil, fmt.Errorf("eth_syncing: %w", err)
	}

	peers, err := c.peerCount(ctx)
	if err != nil {
		return nil, fmt.Errorf("net_peerCount: %w", err)
	}

	chainID, err := c.chainID(ctx)
	if err != nil {
		return nil, fmt.Errorf("eth_chainId: %w", err)
	}

	return &Status{
		BlockNumber: block,
		Syncing:     syncing,
		SyncLag:     syncLag,
		PeerCount:   peers,
		ChainID:     chainID,
	}, nil
}

// rpcCall makes a JSON-RPC 2.0 request and returns the raw result bytes.
func (c *Client) rpcCall(ctx context.Context, method string, params []any) (json.RawMessage, error) {
	payload := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  method,
		"params":  params,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var rpcResp struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rpcResp); err != nil {
		return nil, err
	}
	if rpcResp.Error != nil {
		return nil, fmt.Errorf("RPC error %d: %s", rpcResp.Error.Code, rpcResp.Error.Message)
	}
	return rpcResp.Result, nil
}

func (c *Client) blockNumber(ctx context.Context) (uint64, error) {
	raw, err := c.rpcCall(ctx, "eth_blockNumber", []any{})
	if err != nil {
		return 0, err
	}
	return hexToUint64(raw)
}

func (c *Client) syncLag(ctx context.Context) (lag uint64, syncing bool, err error) {
	raw, err := c.rpcCall(ctx, "eth_syncing", []any{})
	if err != nil {
		return 0, false, err
	}

	// eth_syncing returns false (JSON boolean) when in sync, or an object when syncing.
	var boolResult bool
	if json.Unmarshal(raw, &boolResult) == nil && !boolResult {
		return 0, false, nil
	}

	var syncObj struct {
		CurrentBlock string `json:"currentBlock"`
		HighestBlock string `json:"highestBlock"`
	}
	if err := json.Unmarshal(raw, &syncObj); err != nil {
		return 0, false, err
	}

	current, err := strconv.ParseUint(syncObj.CurrentBlock[2:], 16, 64)
	if err != nil {
		return 0, true, err
	}
	highest, err := strconv.ParseUint(syncObj.HighestBlock[2:], 16, 64)
	if err != nil {
		return 0, true, err
	}
	if highest > current {
		lag = highest - current
	}
	return lag, true, nil
}

func (c *Client) peerCount(ctx context.Context) (int, error) {
	raw, err := c.rpcCall(ctx, "net_peerCount", []any{})
	if err != nil {
		return 0, err
	}
	n, err := hexToUint64(raw)
	return int(n), err
}

func (c *Client) chainID(ctx context.Context) (uint64, error) {
	raw, err := c.rpcCall(ctx, "eth_chainId", []any{})
	if err != nil {
		return 0, err
	}
	return hexToUint64(raw)
}

func hexToUint64(raw json.RawMessage) (uint64, error) {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return 0, err
	}
	s = s[2:] // strip 0x
	return strconv.ParseUint(s, 16, 64)
}
