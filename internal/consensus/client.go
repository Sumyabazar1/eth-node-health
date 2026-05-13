package consensus

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// Status holds the health snapshot of a Lighthouse (consensus layer) node.
type Status struct {
	HeadSlot     uint64
	SyncDistance uint64 // slots behind head (0 when synced)
	IsSyncing    bool
	PeerCount    int
	IsOptimistic bool // true when EL payload validation is still pending
}

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(baseURL string, timeout time.Duration) *Client {
	return &Client{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) GetStatus(ctx context.Context) (*Status, error) {
	sync, err := c.syncStatus(ctx)
	if err != nil {
		return nil, fmt.Errorf("syncing: %w", err)
	}

	peers, err := c.peerCount(ctx)
	if err != nil {
		return nil, fmt.Errorf("peer_count: %w", err)
	}

	return &Status{
		HeadSlot:     sync.HeadSlot,
		SyncDistance: sync.SyncDistance,
		IsSyncing:    sync.IsSyncing,
		IsOptimistic: sync.IsOptimistic,
		PeerCount:    peers,
	}, nil
}

type syncResponse struct {
	HeadSlot     uint64
	SyncDistance uint64
	IsSyncing    bool
	IsOptimistic bool
}

func (c *Client) syncStatus(ctx context.Context) (syncResponse, error) {
	var envelope struct {
		Data struct {
			HeadSlot     string `json:"head_slot"`
			SyncDistance string `json:"sync_distance"`
			IsSyncing    bool   `json:"is_syncing"`
			IsOptimistic bool   `json:"is_optimistic"`
		} `json:"data"`
	}
	if err := c.get(ctx, "/eth/v1/node/syncing", &envelope); err != nil {
		return syncResponse{}, err
	}

	head, err := strconv.ParseUint(envelope.Data.HeadSlot, 10, 64)
	if err != nil {
		return syncResponse{}, fmt.Errorf("parse head_slot: %w", err)
	}
	dist, err := strconv.ParseUint(envelope.Data.SyncDistance, 10, 64)
	if err != nil {
		return syncResponse{}, fmt.Errorf("parse sync_distance: %w", err)
	}

	return syncResponse{
		HeadSlot:     head,
		SyncDistance: dist,
		IsSyncing:    envelope.Data.IsSyncing,
		IsOptimistic: envelope.Data.IsOptimistic,
	}, nil
}

func (c *Client) peerCount(ctx context.Context) (int, error) {
	var envelope struct {
		Data struct {
			Connected string `json:"connected"`
		} `json:"data"`
	}
	if err := c.get(ctx, "/eth/v1/node/peer_count", &envelope); err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(envelope.Data.Connected)
	return n, err
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d from %s", resp.StatusCode, path)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
