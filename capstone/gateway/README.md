# Capstone 6: API Gateway with Rate Limiting

Specification: [course/capstones.md](../../course/capstones.md). Read the section for this capstone first.

## Build and run

```bash
go build -o bin/gateway ./capstone/gateway/cmd/gateway
go run ./capstone/gateway/cmd/gateway --help
go test ./capstone/gateway/...
```

TODO: add the commands that run a full example, with the files in `testdata/`.

## Design choices

For each file, write the data structure or algorithm you chose and the reason.

| File | Data structure or algorithm | Reason |
|---|---|---|
| `config.go` | TODO | TODO |
| `router.go` | TODO | TODO |
| `limiter.go` | TODO | TODO |
| `cache.go` | TODO | TODO |
| `balancer.go` | TODO | TODO |
| `blocklist.go` | TODO | TODO |
| `metrics.go` | TODO | TODO |
| `proxy.go` | TODO | TODO |

## Questions

1. What is the cost of the limiter for each request, and how much memory does it use for 1,000,000 clients?

   _Answer:_ TODO
2. What happens to the hit ratio of the cache and to the load on the upstreams when one upstream is removed, with round robin and with the hash ring?

   _Answer:_ TODO
3. A Bloom filter can give a false positive. What is the effect on a real client, and how can you reduce it?

   _Answer:_ TODO

## Benchmark results

Machine: TODO (CPU, cores, memory, Go version, operating system).

| Benchmark | Input size | Result | Note |
|---|---|---|---|
| TODO | TODO | TODO | TODO |
