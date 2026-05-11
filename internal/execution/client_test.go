package execution

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func newTestServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv
}

func jsonResp(result any) []byte {
	b, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"result":  result,
	})
	return b
}

func TestGetStatus_Synced(t *testing.T) {
	calls := 0
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		calls++

		switch req.Method {
		case "eth_blockNumber":
			w.Write(jsonResp("0x12A05F2")) // 19530226
		case "eth_syncing":
			w.Write(jsonResp(false))
		case "net_peerCount":
			w.Write(jsonResp("0x28")) // 40
		case "eth_chainId":
			w.Write(jsonResp("0x1")) // mainnet
		}
	})

	c := NewClient(srv.URL, 5*time.Second)
	status, err := c.GetStatus(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if status.Syncing {
		t.Error("expected Syncing=false")
	}
	if status.SyncLag != 0 {
		t.Errorf("expected SyncLag=0, got %d", status.SyncLag)
	}
	if status.PeerCount != 40 {
		t.Errorf("expected PeerCount=40, got %d", status.PeerCount)
	}
	if status.ChainID != 1 {
		t.Errorf("expected ChainID=1, got %d", status.ChainID)
	}
	if calls != 4 {
		t.Errorf("expected 4 RPC calls, got %d", calls)
	}
}

func TestGetStatus_Syncing(t *testing.T) {
	srv := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Method string `json:"method"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)

		switch req.Method {
		case "eth_blockNumber":
			w.Write(jsonResp("0x100"))
		case "eth_syncing":
			w.Write(jsonResp(map[string]string{
				"currentBlock": "0x100",
				"highestBlock": "0x200",
			}))
		case "net_peerCount":
			w.Write(jsonResp("0x5"))
		case "eth_chainId":
			w.Write(jsonResp("0x1"))
		}
	})

	c := NewClient(srv.URL, 5*time.Second)
	status, err := c.GetStatus(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !status.Syncing {
		t.Error("expected Syncing=true")
	}
	if status.SyncLag != 256 { // 0x200 - 0x100
		t.Errorf("expected SyncLag=256, got %d", status.SyncLag)
	}
}

func TestGetStatus_Unreachable(t *testing.T) {
	c := NewClient("http://127.0.0.1:19999", 1*time.Second)
	_, err := c.GetStatus(context.Background())
	if err == nil {
		t.Error("expected an error for unreachable host")
	}
}
