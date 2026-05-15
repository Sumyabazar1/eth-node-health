package display

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/olekukonko/tablewriter"
	"github.com/sumyabazar1/eth-node-health/internal/consensus"
	"github.com/sumyabazar1/eth-node-health/internal/execution"
)

// NodeStatus is the combined view of both layers.
type NodeStatus struct {
	Node      string             `json:"node"`
	Execution *execution.Status  `json:"execution"`
	Consensus *consensus.Status  `json:"consensus"`
	Healthy   bool               `json:"healthy"`
	Issues    []string           `json:"issues,omitempty"`
}

func (s *NodeStatus) evaluate() {
	s.Healthy = true
	if s.Execution != nil {
		if s.Execution.PeerCount < 3 {
			s.Issues = append(s.Issues, fmt.Sprintf("geth peers low (%d)", s.Execution.PeerCount))
			s.Healthy = false
		}
		if s.Execution.Syncing && s.Execution.SyncLag > 1000 {
			s.Issues = append(s.Issues, fmt.Sprintf("geth sync lag %d blocks", s.Execution.SyncLag))
			s.Healthy = false
		}
	}
	if s.Consensus != nil {
		if s.Consensus.PeerCount < 10 {
			s.Issues = append(s.Issues, fmt.Sprintf("lighthouse peers low (%d)", s.Consensus.PeerCount))
			s.Healthy = false
		}
		if s.Consensus.SyncDistance > 100 {
			s.Issues = append(s.Issues, fmt.Sprintf("lighthouse sync distance %d slots", s.Consensus.SyncDistance))
			s.Healthy = false
		}
	}
}

func WriteTable(w io.Writer, statuses []*NodeStatus) {
	for _, s := range statuses {
		s.evaluate()
	}

	// ── Execution layer table ─────────────────────────────────────────────────
	fmt.Fprintln(w, "\n── Execution Layer (Geth) ──")
	el := tablewriter.NewWriter(w)
	el.SetHeader([]string{"Node", "Block", "Syncing", "Lag (blocks)", "Peers", "Chain ID"})
	el.SetBorder(false)
	el.SetColumnSeparator("  ")
	el.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	el.SetAlignment(tablewriter.ALIGN_LEFT)
	el.SetHeaderLine(true)

	for _, s := range statuses {
		if s.Execution == nil {
			el.Append([]string{s.Node, "ERROR", "-", "-", "-", "-"})
			continue
		}
		ex := s.Execution
		syncing := "no"
		if ex.Syncing {
			syncing = "yes"
		}
		el.Append([]string{
			s.Node,
			fmt.Sprintf("%d", ex.BlockNumber),
			syncing,
			fmt.Sprintf("%d", ex.SyncLag),
			fmt.Sprintf("%d", ex.PeerCount),
			fmt.Sprintf("%d", ex.ChainID),
		})
	}
	el.Render()

	// ── Consensus layer table ─────────────────────────────────────────────────
	fmt.Fprintln(w, "\n── Consensus Layer (Lighthouse) ──")
	cl := tablewriter.NewWriter(w)
	cl.SetHeader([]string{"Node", "Head Slot", "Syncing", "Distance (slots)", "Peers", "Optimistic"})
	cl.SetBorder(false)
	cl.SetColumnSeparator("  ")
	cl.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	cl.SetAlignment(tablewriter.ALIGN_LEFT)
	cl.SetHeaderLine(true)

	for _, s := range statuses {
		if s.Consensus == nil {
			cl.Append([]string{s.Node, "ERROR", "-", "-", "-", "-"})
			continue
		}
		cs := s.Consensus
		syncing := "no"
		if cs.IsSyncing {
			syncing = "yes"
		}
		opt := "no"
		if cs.IsOptimistic {
			opt = "yes"
		}
		cl.Append([]string{
			s.Node,
			fmt.Sprintf("%d", cs.HeadSlot),
			syncing,
			fmt.Sprintf("%d", cs.SyncDistance),
			fmt.Sprintf("%d", cs.PeerCount),
			opt,
		})
	}
	cl.Render()

	// ── Health summary ────────────────────────────────────────────────────────
	fmt.Fprintln(w, "\n── Health Summary ──")
	unhealthy := 0
	for _, s := range statuses {
		icon := "OK"
		if !s.Healthy {
			icon = "WARN"
			unhealthy++
		}
		if len(s.Issues) > 0 {
			fmt.Fprintf(w, "  [%s]  %s: %s\n", icon, s.Node, strings.Join(s.Issues, "; "))
		} else {
			fmt.Fprintf(w, "  [%s]  %s\n", icon, s.Node)
		}
	}
	fmt.Fprintln(w)

	if unhealthy > 0 {
		fmt.Fprintf(w, "%d/%d node(s) have issues.\n", unhealthy, len(statuses))
	} else {
		fmt.Fprintf(w, "All %d node(s) healthy.\n", len(statuses))
	}
}

func WriteJSON(w io.Writer, statuses []*NodeStatus) error {
	for _, s := range statuses {
		s.evaluate()
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(statuses)
}
