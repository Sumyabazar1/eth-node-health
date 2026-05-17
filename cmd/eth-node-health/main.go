package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"
	"github.com/sumyabazar1/eth-node-health/internal/consensus"
	"github.com/sumyabazar1/eth-node-health/internal/display"
	"github.com/sumyabazar1/eth-node-health/internal/execution"
)

var (
	executionRPCs  []string
	consensusAPIs  []string
	timeout        time.Duration
	outputJSON     bool
	watchInterval  time.Duration
	nodeNames      []string
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "eth-node-health",
	Short: "Check the health of Ethereum execution + consensus nodes",
	Long: `eth-node-health polls one or more Ethereum nodes and reports:
  - Execution layer (Geth): block number, sync state, peer count, chain ID
  - Consensus layer (Lighthouse): head slot, sync distance, peer count

Multiple nodes can be checked in parallel by repeating the flags:
  eth-node-health \
    --execution-rpc http://node1:8545 --consensus-api http://node1:5052 \
    --execution-rpc http://node2:8545 --consensus-api http://node2:5052`,
	RunE: run,
}

func init() {
	rootCmd.Flags().StringArrayVar(&executionRPCs, "execution-rpc", []string{"http://localhost:8545"},
		"Geth JSON-RPC endpoint(s). Repeat for multiple nodes.")
	rootCmd.Flags().StringArrayVar(&consensusAPIs, "consensus-api", []string{"http://localhost:5052"},
		"Lighthouse HTTP API endpoint(s). Must match count of --execution-rpc.")
	rootCmd.Flags().StringArrayVar(&nodeNames, "name", nil,
		"Human-readable node label(s). Defaults to the execution RPC hostname.")
	rootCmd.Flags().DurationVar(&timeout, "timeout", 10*time.Second,
		"Per-request timeout.")
	rootCmd.Flags().BoolVar(&outputJSON, "json", false,
		"Output as JSON instead of a table.")
	rootCmd.Flags().DurationVar(&watchInterval, "watch", 0,
		"Continuously poll at this interval (e.g. --watch 30s). 0 = run once.")
}

func run(cmd *cobra.Command, _ []string) error {
	if len(executionRPCs) != len(consensusAPIs) {
		return fmt.Errorf("--execution-rpc and --consensus-api must be provided the same number of times (got %d and %d)",
			len(executionRPCs), len(consensusAPIs))
	}

	names := make([]string, len(executionRPCs))
	for i, rpc := range executionRPCs {
		if i < len(nodeNames) && nodeNames[i] != "" {
			names[i] = nodeNames[i]
		} else {
			// Default name: strip scheme, use host
			names[i] = strings.TrimPrefix(strings.TrimPrefix(rpc, "https://"), "http://")
		}
	}

	check := func() error {
		ctx, cancel := context.WithTimeout(context.Background(), timeout*time.Duration(len(executionRPCs)+1))
		defer cancel()

		statuses := make([]*display.NodeStatus, len(executionRPCs))
		var wg sync.WaitGroup

		for i := range executionRPCs {
			i := i
			wg.Add(1)
			go func() {
				defer wg.Done()
				statuses[i] = fetchStatus(ctx, names[i], executionRPCs[i], consensusAPIs[i])
			}()
		}
		wg.Wait()

		if outputJSON {
			return display.WriteJSON(os.Stdout, statuses)
		}
		display.WriteTable(os.Stdout, statuses)
		return nil
	}

	if watchInterval > 0 {
		for {
			if err := check(); err != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", err)
			}
			fmt.Printf("\n[refreshing every %s — Ctrl-C to quit]\n", watchInterval)
			time.Sleep(watchInterval)
		}
	}
	return check()
}

func fetchStatus(ctx context.Context, name, elRPC, clAPI string) *display.NodeStatus {
	s := &display.NodeStatus{Node: name}

	elClient := execution.NewClient(elRPC, 8*time.Second)
	clClient := consensus.NewClient(clAPI, 8*time.Second)

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		status, err := elClient.GetStatus(ctx)
		if err != nil {
			s.Issues = append(s.Issues, fmt.Sprintf("execution: %v", err))
			return
		}
		s.Execution = status
	}()

	go func() {
		defer wg.Done()
		status, err := clClient.GetStatus(ctx)
		if err != nil {
			s.Issues = append(s.Issues, fmt.Sprintf("consensus: %v", err))
			return
		}
		s.Consensus = status
	}()

	wg.Wait()
	return s
}
