# kv-store

A concurrent, in-memory key-value store built in Go from scratch — TCP server, goroutine-per-connection handling, mutex-synchronized storage, TTL expiry, and crash-safe persistence via an append-only log.

No external dependencies. Pure Go standard library.

## Features

- **SET / GET / DELETE** over a simple line-based TCP protocol
- **TTL support** — keys can expire after N seconds
- **Concurrent-safe** — `sync.RWMutex` allows parallel reads, exclusive writes
- **Crash recovery** — every write is logged to an append-only file (AOF) and replayed on startup
- **Background TTL sweeper** — expired keys cleaned up every 1s, independent of read/write traffic
- **Dockerized** — multi-stage build, ~20MB final image

## Architecture

```
kv-store/
├── main.go                 # wires store, AOF, server together
├── server/
│   ├── server.go           # TCP listener, spawns goroutine per connection
│   └── handler.go          # parses commands, routes to store
├── store/
│   ├── store.go            # RWMutex-protected map, core ops
│   └── ttl.go              # background goroutine, sweeps expired keys
├── persistence/
│   └── aof.go              # append-only log: write + startup replay
├── Dockerfile
└── go.mod
```

## Protocol

Plain text, newline-terminated, space-separated:

```
SET <key> <value>
SET <key> <value> TTL <seconds>
GET <key>
DELETE <key>
```

Responses: `OK`, `NIL` (key missing/expired), or `ERR <reason>`.

## Run locally

```bash
go mod tidy
go run main.go
```

Server listens on `:6379`.

## Test it

```bash
echo "SET foo bar" | nc localhost 6379
echo "GET foo" | nc localhost 6379
echo "SET x 10 TTL 5" | nc localhost 6379
```

## Run with Docker

```bash
docker build -t kv-store .
docker run -p 6379:6379 -v $(pwd)/data:/app/data kv-store
```

## Design notes

- **Goroutine per connection** — simple model, scales well for this workload; each client connection is handled independently without blocking others.
- **RWMutex over Mutex** — reads (GET) don't block each other, only writes (SET/DELETE) take exclusive lock. Matters under read-heavy load.
- **Lazy + active expiry** — expired keys are skipped on read (lazy) *and* swept periodically by a background goroutine (active), so memory doesn't leak from keys that are never re-read.
- **AOF over snapshotting** — every mutation is appended to disk immediately; replay on startup rebuilds state by re-executing the log. Simpler than snapshotting, trades off larger log files over time (no compaction implemented).

## Known limitations

- TTL is replayed as a relative duration, not an absolute timestamp — a key with 30s TTL replayed 10 minutes after a restart gets a fresh 30s, not "already expired." A production fix would log absolute expiry (`SET key value EXPIRY <unix_ts>`).
- No AOF compaction — log grows unbounded with write volume.
- No clustering/replication — single-node only.
