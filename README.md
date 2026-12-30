# micro-redis-go

A small Redis-like key-value server written in Go, built to learn networking, concurrency and durability.

## Features
- Speaks RESP, so `redis-cli` can connect to it
- Commands: `PING`, `SET`, `GET`, `DEL`
- Handles many clients at once (one goroutine per connection)
- Append-only log, synced to disk before replying `OK`
- Recovers after a crash, including a half-written last record

## Run
Requires Go 1.27.4+.

```
go run .
```

In another terminal:

```
redis-cli -p 6379
> SET name hello
OK
> GET name
"hello"
```

## Test
```
go test -race ./...
```

## Benchmark
`redis-benchmark -p 6379 -t set,get -n 10000 -q` (50 clients, WSL on a laptop)

| Command | Requests/s | p50 latency |
|---|---|---|
| SET | ~295 | ~157 ms |
| GET | ~69,000 | ~0.36 ms |

SET is much slower because every write is fsynced while holding a global lock.

## Limitations and next steps
- No checksum (CRC32) on log records yet
- The log grows forever (no compaction)
- `DEL` accepts only one key
- Possible speedup: group commit (one fsync for many writes)

## What I learned
- How to split a continuous TCP byte stream into commands using RESP. A command is an array (`*<count>\r\n`), and each element is `$<length>\r\n<data>\r\n`. The server reads exactly `<length>` bytes, so the data itself may contain `\r\n`.
- When `write` returns, the data is not necessarily on disk yet. It sits in a kernel buffer called the page cache and is written to disk later. The `fsync` system call (`f.Sync()` in Go) forces it to disk before the server replies `OK`.