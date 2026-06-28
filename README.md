# SearchCloud233 Server

High-performance search engine server written in Go. Replaces Elasticsearch's JVM architecture with native Go performance.

## Features

- **Custom LSM-tree** with bloom filters and level-based compaction
- **Inverted index** for full-text search with tokenization
- **Columnar storage** for analytics and aggregations
- **HNSW vector index** for semantic search (planned)
- **Native distributed cluster** via Raft consensus
- **Consistent hashing** with 256 virtual nodes for shard distribution
- **Hot/Warm/Cold auto-tiering** with configurable migration
- **gRPC + REST API** with auto-generated gateway
- **Elasticsearch query DSL** compatibility layer
- **Structured logging** with levels (debug/info/warn/error)
- **Metrics endpoint** with p50/p99 latency tracking
- **Config validation** for all settings
- **Graceful shutdown** with 30s drain timeout

## Quick Start

```bash
# Build
go build -o searchcloud233-server ./cmd/server/

# Run standalone (default config)
./searchcloud233-server -config config.yaml

# Run with custom config
./searchcloud233-server -config /path/to/config.yaml
```

## Configuration

```yaml
server:
  addr: "0.0.0.0:9000"        # gRPC listen address
  rest_addr: ":8080"           # REST API listen address
  data_dir: "/var/lib/searchcloud233"

cluster:
  node_id: "node-1"
  seeds: []                    # Bootstrap nodes for cluster join
  raft:
    election_tick: 10
    heartbeat_tick: 3

storage:
  tier: ssd                    # ssd | hdd | object
  lsm:
    memtable_size: 64MB
    bloom_filter_bits: 10
    compaction_concurrency: 4

index:
  default_replicas: 3
  default_replication: sync    # sync | async

tiering:
  auto_migrate: true
  hot_to_warm_days: 7
  warm_to_cold_days: 30
```

## API

### gRPC (port 9000)

```protobuf
service SearchCloud {
  rpc CreateIndex(CreateIndexReq) returns (CreateIndexRes);
  rpc IndexDoc(IndexDocReq) returns (IndexDocRes);
  rpc Search(SearchReq) returns (SearchRes);
  rpc Aggregate(AggregateReq) returns (AggregateRes);
  rpc ClusterStatus(ClusterStatusReq) returns (ClusterStatusRes);
  // ... more methods
}
```

### REST (port 8080)

```bash
# Cluster status
curl http://localhost:8080/v1/cluster/status

# ES compatibility
curl -X POST http://localhost:8080/es/products/_search \
  -H "Content-Type: application/json" \
  -d '{"query": {"match": {"title": "wireless"}}}'
```

### Metrics

```bash
curl http://localhost:8080/metrics
# Returns: uptime, request counts, p50/p99 latency, indexed docs
```

## Testing

```bash
# Unit tests
go test -v ./internal/...

# Integration tests (single node)
go test -v ./test/ -run TestSingleNode

# Cluster tests (3 nodes)
go test -v ./test/ -run TestCluster

# Docker cluster tests
docker compose up -d
go test -v ./test/ -run TestDocker
```

## Docker

```bash
# Build image
docker compose build

# Start 3-node cluster
docker compose up -d

# Check status
curl http://localhost:8081/v1/cluster/status

# Scale down
docker compose stop node3

# Scale up
docker compose start node3

# Stop all
docker compose down
```

## Architecture

```
searchcloud233-server/
├── cmd/server/main.go          # Entry point
├── internal/
│   ├── config/                 # Configuration loading + validation
│   ├── engine/
│   │   ├── lsm/                # Custom LSM-tree (memtable, WAL, SSTable, bloom, compaction)
│   │   ├── indexer/            # Document indexing + inverted index
│   │   ├── search/             # Query executor (match, term, bool)
│   │   ├── columnar/           # Columnar storage for analytics
│   │   └── query/              # Query parser + ES compatibility
│   ├── distributed/            # Consistent hashing
│   ├── observability/          # Metrics + structured logging
│   └── server/                 # gRPC + REST server
├── proto/                      # Protobuf definitions
├── test/                       # Integration tests
├── docker-compose.yml          # 3-node cluster
└── Dockerfile                  # Multi-stage build
```

## License

MIT
