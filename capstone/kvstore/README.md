# Capstone 1: In-Memory Key-Value Store

Specification: [course/capstones.md](../../course/capstones.md). Read the section for this capstone first.

## Build and run

```bash
go build -o bin/kvstore ./capstone/kvstore/cmd/kvstore
go run ./capstone/kvstore/cmd/kvstore --help
go test ./capstone/kvstore/...
```

TODO: add the commands that run a full example, with the files in `testdata/`.

## Design choices

For each file, write the data structure or algorithm you chose and the reason.

| File | Data structure or algorithm | Reason |
|---|---|---|
| `server.go` | TODO | TODO |
| `protocol.go` | TODO | TODO |
| `store.go` | TODO | TODO |
| `zset.go` | TODO | TODO |
| `snapshot.go` | TODO | TODO |

## Questions

1. Which data structure did you use for each feature? Why?

   _Answer:_ TODO
2. What is the time complexity of each command?

   _Answer:_ TODO
3. Where is the main bottleneck under load? How did you find it?

   _Answer:_ TODO

## Benchmark results

Machine: TODO (CPU, cores, memory, Go version, operating system).

| Benchmark | Input size | Result | Note |
|---|---|---|---|
| TODO | TODO | TODO | TODO |
