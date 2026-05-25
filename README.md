# eth-node-health

A fast CLI tool that polls one or more Ethereum nodes and prints a clean health summary — sync state, peer count, chain head, and disk status — for both the execution layer (Geth) and consensus layer (Lighthouse).

## Install

```bash
go install github.com/sumyabazar1/eth-node-health/cmd/eth-node-health@latest
```

Or build from source:
```bash
git clone https://github.com/sumyabazar1/eth-node-health
cd eth-node-health
make build
./eth-node-health --help
```

## Usage

```bash
# Single node (defaults to localhost)
eth-node-health

# Explicit endpoints
eth-node-health \
  --execution-rpc http://10.0.1.100:8545 \
  --consensus-api http://10.0.1.100:5052 \
  --name mainnet-node-1

# Multiple nodes in parallel
eth-node-health \
  --execution-rpc http://10.0.1.100:8545 --consensus-api http://10.0.1.100:5052 --name node-1 \
  --execution-rpc http://10.0.1.101:8545 --consensus-api http://10.0.1.101:5052 --name node-2

# JSON output (pipe to jq, Datadog, etc.)
eth-node-health --json | jq '.[] | select(.healthy == false)'

# Watch mode — refresh every 30 seconds
eth-node-health --watch 30s
```

## Example output

```
── Execution Layer (Geth) ──
NODE            BLOCK       SYNCING  LAG (BLOCKS)  PEERS  CHAIN ID
node-1          20345112    no       0             42     1
node-2          20345109    no       0             38     1

── Consensus Layer (Lighthouse) ──
NODE            HEAD SLOT   SYNCING  DISTANCE (SLOTS)  PEERS  OPTIMISTIC
node-1          9214880     no       0                 76     no
node-2          9214877     no       0                 61     no

── Health Summary ──
  [OK]    node-1
  [OK]    node-2

All 2 node(s) healthy.
```

When a node is degraded:
```
── Health Summary ──
  [WARN]  node-2: geth peers low (2); lighthouse sync distance 450 slots

1/2 node(s) have issues.
```

## JSON output

```json
[
  {
    "node": "node-1",
    "execution": {
      "BlockNumber": 20345112,
      "Syncing": false,
      "SyncLag": 0,
      "PeerCount": 42,
      "ChainID": 1
    },
    "consensus": {
      "HeadSlot": 9214880,
      "SyncDistance": 0,
      "IsSyncing": false,
      "PeerCount": 76,
      "IsOptimistic": false
    },
    "healthy": true
  }
]
```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--execution-rpc` | `http://localhost:8545` | Geth JSON-RPC endpoint. Repeat for multiple nodes. |
| `--consensus-api` | `http://localhost:5052` | Lighthouse HTTP API endpoint. Repeat to match. |
| `--name` | RPC hostname | Human-readable node label. Repeat to match. |
| `--timeout` | `10s` | Per-request timeout. |
| `--json` | false | Output as JSON instead of table. |
| `--watch` | `0` | Continuously poll at this interval. `0` = run once. |

## Health thresholds

| Check | Threshold | Classification |
|-------|-----------|---------------|
| Geth peer count | < 3 | WARN |
| Geth sync lag | > 1000 blocks | WARN |
| Lighthouse peer count | < 10 | WARN |
| Lighthouse sync distance | > 100 slots | WARN |

## Exit codes

| Code | Meaning |
|------|---------|
| 0 | All nodes healthy |
| 1 | One or more nodes have issues or are unreachable |

This makes it straightforward to use in monitoring scripts and cron jobs.

## Development

```bash
make test    # run tests with -race
make build   # build binary
make lint    # golangci-lint
```

## License

MIT
