# SearchCloud233 Server

High-performance search engine server written in Go. Replaces Elasticsearch's JVM architecture with native Go performance.

## Features

- Custom LSM-tree storage engine
- Inverted index for full-text search
- Columnar storage for analytics/aggregations
- HNSW vector index for semantic search
- Native distributed cluster via Raft consensus
- Consistent hashing for shard distribution
- Hot/Warm/Cold auto-tiering
- gRPC + REST API
- Elasticsearch query DSL compatibility

## Quick Start

```bash
# Build
go build -o searchcloud233-server ./cmd/server/

# Run standalone
./searchcloud233-server -config config.yaml
```

## Configuration

See `config.yaml` for all options.

## API

- gRPC: `localhost:9000`
- REST: `localhost:8080`
- ES compat: `localhost:8080/es/{index}/_search`

## License

MIT
