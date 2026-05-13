package consensus

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func newTestServer(t *testing.T, mux map[string]any) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		result, ok := mux[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestGetStatus_Synced(t *testing.T) {
	srv := newTestServer(t, map[string]any{
		"/eth/v1/node/syncing": map[string]any{
			"data": map[string]any{
				"head_slot":     "9000000",
				"sync_distance": "0",
				"is_syncing":    false,
				"is_optimistic": false,
			},
		},
		"/eth/v1/node/peer_count": map[string]any{
			"data": map[string]any{
				"connected": "72",
			},
		},
	})

	c := NewClient(srv.URL, 5*time.Second)
	status, err := c.GetStatus(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if status.IsSyncing {
		t.Error("expected IsSyncing=false")
	}
	if status.SyncDistance != 0 {
		t.Errorf("expected SyncDistance=0, got %d", status.SyncDistance)
	}
	if status.HeadSlot != 9_000_000 {
		t.Errorf("expected HeadSlot=9000000, got %d", status.HeadSlot)
	}
	if status.PeerCount != 72 {
		t.Errorf("expected PeerCount=72, got %d", status.PeerCount)
	}
}

func TestGetStatus_Syncing(t *testing.T) {
	srv := newTestServer(t, map[string]any{
		"/eth/v1/node/syncing": map[string]any{
			"data": map[string]any{
				"head_slot":     "8999500",
				"sync_distance": "500",
				"is_syncing":    true,
				"is_optimistic": true,
			},
		},
		"/eth/v1/node/peer_count": map[string]any{
			"data": map[string]any{"connected": "45"},
		},
	})

	c := NewClient(srv.URL, 5*time.Second)
	status, err := c.GetStatus(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !status.IsSyncing {
		t.Error("expected IsSyncing=true")
	}
	if status.SyncDistance != 500 {
		t.Errorf("expected SyncDistance=500, got %d", status.SyncDistance)
	}
	if !status.IsOptimistic {
		t.Error("expected IsOptimistic=true")
	}
}
